package academicrules

import (
	"context"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/audit"
	"app/grading"
	"app/models"
)

// Edit shows the grading and progression rules, with the default scale
// until the institution saves its own.
func Edit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, access.Can(r, models.Foundation, models.View)); err != nil {
		return web.Fail(err)
	}

	props, err := Current(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Academics/Rules", props)
}

// Current is the rules in force, their grade bands and whether the person
// may change them.
func Current(r *web.Request) (inertia.Props, error) {
	rules, err := models.CurrentAcademicRules(r)
	if err != nil {
		return nil, err
	}
	bands, err := currentBands(r)
	if err != nil {
		return nil, err
	}
	canEdit, err := auth.Can(r, access.CanUniversityWide(r, models.Foundation, models.Enter))
	if err != nil {
		return nil, err
	}

	return inertia.Props{"rules": rules, "bands": bands, "canEdit": canEdit}, nil
}

func currentBands(ctx context.Context) ([]models.GradeBand, error) {
	bands, err := model.Query[models.GradeBand]().OrderByDesc("min_mark").Get(ctx)
	if err != nil || len(bands) > 0 {
		return bands, err
	}

	return grading.DefaultBands(), nil
}

type Band struct {
	Letter  string          `json:"letter" transform:"uppercase"`
	MinMark int16           `json:"min_mark"`
	MaxMark int16           `json:"max_mark"`
	Points  numeric.Decimal `json:"points"`
	Passing bool            `json:"passing"`
}

type Form struct {
	CAWeight            int16           `json:"ca_weight"`
	ExamWeight          int16           `json:"exam_weight"`
	PassMark            int16           `json:"pass_mark"`
	CompensationEnabled bool            `json:"compensation_enabled"`
	CompensationMinMark int16           `json:"compensation_min_mark"`
	CompensationMinGPA  numeric.Decimal `json:"compensation_min_gpa"`
	ProbationCGPA       numeric.Decimal `json:"probation_cgpa"`
	ResitCapLetter      string          `json:"resit_cap_letter" transform:"uppercase"`
	AttendanceThreshold int16           `json:"attendance_threshold"`
	MinCredits          int16           `json:"min_credits"`
	MaxCredits          int16           `json:"max_credits"`
	Bands               []Band          `json:"bands"`
}

func onScale(points numeric.Decimal) bool {
	return points.Sign() >= 0 && points.Cmp(numeric.MustParse("4.00")) <= 0
}

func (Form) Authorize(r *web.Request) error {
	return auth.Authorize(r, access.CanUniversityWide(r, models.Foundation, models.Enter))
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CAWeight, rule.Between[int16](0, 100)),
		rule.Field(&f.ExamWeight, rule.Between[int16](0, 100)),
		rule.Field(&f.PassMark, rule.Required, rule.Between[int16](1, 100)),
		rule.Field(&f.CompensationMinMark, rule.Between[int16](0, 100), rule.LTE(&f.PassMark)),
		rule.Field(&f.ResitCapLetter, rule.Required, rule.Max(4)),
		rule.Field(&f.AttendanceThreshold, rule.Between[int16](0, 100)),
		rule.Field(&f.MinCredits, rule.Between[int16](0, 99)),
		rule.Field(&f.MaxCredits, rule.Required, rule.Between[int16](1, 99), rule.GTE(&f.MinCredits)),
		rule.Field(&f.Bands, rule.Required, rule.Max(20)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if form.CAWeight+form.ExamWeight != 100 {
		return web.Invalid("exam_weight", "CA and exam weights must add up to 100.")
	}

	for field, value := range map[string]numeric.Decimal{"compensation_min_gpa": form.CompensationMinGPA, "probation_cgpa": form.ProbationCGPA} {
		if !onScale(value) {
			return web.Invalid(field, "Use a GPA from 0.00 to 4.00.")
		}
	}

	bands := make([]models.GradeBand, len(form.Bands))
	for i, b := range form.Bands {
		bands[i] = models.GradeBand{Letter: b.Letter, MinMark: b.MinMark, MaxMark: b.MaxMark, Points: b.Points, Passing: b.Passing}
	}
	for _, b := range bands {
		if !onScale(b.Points) || b.Letter == "" {
			return web.Invalid("bands", "Each band needs a letter and points from 0.00 to 4.00.")
		}
	}
	if problems := grading.Problems(bands); len(problems) > 0 {
		return web.Invalid("bands", problems[0])
	}
	if !slices.ContainsFunc(bands, func(b models.GradeBand) bool { return b.Letter == form.ResitCapLetter }) {
		return web.Invalid("resit_cap_letter", "The resit cap must be one of the scale's letters.")
	}

	before, err := models.CurrentAcademicRules(r)
	if err != nil {
		return web.Fail(err)
	}
	after := before
	after.CAWeight, after.ExamWeight, after.PassMark = form.CAWeight, form.ExamWeight, form.PassMark
	after.CompensationEnabled, after.CompensationMinMark, after.CompensationMinGPA = form.CompensationEnabled, form.CompensationMinMark, form.CompensationMinGPA
	after.ProbationCGPA, after.ResitCapLetter, after.AttendanceThreshold = form.ProbationCGPA, form.ResitCapLetter, form.AttendanceThreshold
	after.MinCredits, after.MaxCredits = form.MinCredits, form.MaxCredits

	oldBands, err := currentBands(r)
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if after.ID == 0 {
			if err := model.Create(ctx, &after); err != nil {
				return err
			}
		} else if err := model.Save(ctx, &after); err != nil {
			return err
		}

		if _, err := model.Query[models.GradeBand]().WhereRaw("1 = 1").Delete(ctx); err != nil {
			return err
		}
		for i := range bands {
			if err := model.Create(ctx, &bands[i]); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	err = audit.Record(r, audit.Entry{
		Action: "academic_rules.updated",
		Before: map[string]any{"rules": before, "bands": oldBands},
		After:  map[string]any{"rules": after, "bands": bands},
	})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "rulesSaved")

	return web.Back()
}
