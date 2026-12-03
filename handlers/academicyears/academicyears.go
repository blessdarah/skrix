package academicyears

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/audit"
	"app/models"
)

// Index is the academic calendar: years, their semesters, and the windows
// that open and close other modules.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, access.Can(r, models.Foundation, models.View)); err != nil {
		return web.Fail(err)
	}

	years, err := model.Query[models.AcademicYear]().With("semesters", "windows").OrderByDesc("starts_on").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	faculties, err := model.Query[models.Faculty]().With("departments").OrderBy("code").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	canEdit, err := auth.Can(r, access.CanUniversityWide(r, models.Foundation, models.Enter))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Academics/Calendar", inertia.Props{
		"years":       years,
		"faculties":   faculties,
		"windowKinds": models.WindowKinds,
		"now":         date.Now(r),
		"canEdit":     canEdit,
	})
}

type Form struct {
	Name      string    `json:"name"`
	StartsOn  date.Date `json:"starts_on"`
	EndsOn    date.Date `json:"ends_on"`
	IsCurrent bool      `json:"is_current"`
}

func (Form) Authorize(r *web.Request) error {
	return auth.Authorize(r, access.CanUniversityWide(r, models.Foundation, models.Enter))
}

func (f *Form) Rules(r *web.Request) (validation.Rules, error) {
	unique := model.Unique[models.AcademicYear]("name")
	if id := r.PathValue("year"); id != "" {
		unique = unique.Ignore(id)
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(20), unique),
		rule.Field(&f.StartsOn, rule.Required),
		rule.Field(&f.EndsOn, rule.Required, rule.After(&f.StartsOn)),
	), nil
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	year := models.AcademicYear{Name: form.Name, StartsOn: form.StartsOn, EndsOn: form.EndsOn}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &year); err != nil {
			return err
		}

		return makeCurrent(ctx, &year, form.IsCurrent)
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := audit.Record(r, audit.Entry{Action: "academic_year.created", Subject: &audit.Subject{Type: "academic_year", ID: year.ID}, After: year}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	year, err := model.FromRoute[models.AcademicYear](r, "year")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	before := year
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &year, db.Values{"name": form.Name, "starts_on": form.StartsOn, "ends_on": form.EndsOn}); err != nil {
			return err
		}

		return makeCurrent(ctx, &year, form.IsCurrent)
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := audit.Record(r, audit.Entry{Action: "academic_year.updated", Subject: &audit.Subject{Type: "academic_year", ID: year.ID}, Before: before, After: year}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// makeCurrent marks the year current and unmarks the one before it, since
// only one year can be current.
func makeCurrent(ctx context.Context, year *models.AcademicYear, current bool) error {
	if !current {
		if year.IsCurrent {
			return model.Update(ctx, year, db.Values{"is_current": false})
		}
		return nil
	}

	if _, err := model.Query[models.AcademicYear]().WhereNe("id", year.ID).WhereEq("is_current", true).Update(ctx, db.Values{"is_current": false}); err != nil {
		return err
	}

	return model.Update(ctx, year, db.Values{"is_current": true})
}
