// Package intakes is where admissions sets up its campaigns.
package intakes

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/admissions"
	"app/audit"
	"app/calendar"
	"app/models"
)

type row struct {
	models.AdmissionIntake
	ProgrammeCount int   `json:"programme_count"`
	Places         int64 `json:"places"`
}

// Index lists the intakes, newest year first.
func Index(r *web.Request) *web.Response {
	if err := admissions.MayView(r); err != nil {
		return web.Fail(err)
	}
	visible, err := admissions.VisibleIntakes(r)
	if err != nil {
		return web.Fail(err)
	}
	intakes, err := model.Query[models.AdmissionIntake]().With("academic_year", "programmes").Scope(visible).
		WhereIn("status", []any{models.IntakeDraft, models.IntakeOpen, models.IntakeClosed}).
		OrderByDesc("created_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	rows := make([]row, 0, len(intakes))
	for _, intake := range intakes {
		var places int64
		for _, p := range intake.Programmes {
			places += int64(p.Places)
		}
		count := len(intake.Programmes)
		intake.Programmes = nil
		rows = append(rows, row{intake, count, places})
	}

	years, err := model.Query[models.AcademicYear]().OrderByDesc("starts_on").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	current, err := calendar.Current(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Students/Admissions", inertia.Props{
		"intakes":   rows,
		"years":     years,
		"current":   current,
		"today":     date.Today(r),
		"canManage": admissions.MaySetUp(r) == nil,
	})
}

type NewIntake struct {
	AcademicYearID int64  `json:"academic_year_id"`
	Name           string `json:"name"`
}

func (NewIntake) Authorize(r *web.Request) error { return admissions.MaySetUp(r) }

func (f *NewIntake) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AcademicYearID, rule.Required, model.Exists[models.AcademicYear]("id")),
		rule.Field(&f.Name, rule.Required, rule.Max(80)),
	)
}

// Store starts a draft intake, its dates taken from the year's admission
// window and asking for the usual documents.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewIntake]()
	if err != nil {
		return web.Fail(err)
	}
	year, err := model.Find[models.AcademicYear](r, form.AcademicYearID)
	if err != nil {
		return web.Fail(err)
	}
	code, err := admissions.UniqueCode(r, year, form.Name)
	if err != nil {
		return web.Fail(err)
	}
	intake := models.AdmissionIntake{
		AcademicYearID: year.ID, Code: code, Name: strings.TrimSpace(form.Name),
		Documents: db.NewJSON(slices.Clone(admissions.DefaultDocuments)), CreatedByID: models.CurrentUser(r).ID,
	}
	window, err := admissions.Window(r, year.ID)
	if err != nil {
		return web.Fail(err)
	}
	if window != nil {
		opens, closes := date.Of(window.OpensAt), date.Of(window.ClosesAt)
		intake.OpensOn, intake.ClosesOn = &opens, &closes
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &intake); err != nil {
			return err
		}

		return audit.Record(r.WithContext(ctx), audit.Entry{
			Action: "admission_intake.created", Subject: &audit.Subject{Type: admissions.Subject, ID: intake.ID}, After: intake,
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/staff/students/intakes/" + strconv.FormatInt(intake.ID, 10))
}

// Show is the intake's set-up, one step at a time while it is a draft.
func Show(r *web.Request) *web.Response {
	if err := admissions.MayView(r); err != nil {
		return web.Fail(err)
	}
	intake, err := Find(r)
	if err != nil {
		return web.Fail(err)
	}
	programmes, err := model.Query[models.Programme]().With("department.faculty").OrderBy("code").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	window, err := admissions.Window(r, intake.AcademicYearID)
	if err != nil {
		return web.Fail(err)
	}
	deans, err := admissions.Deans(r)
	if err != nil {
		return web.Fail(err)
	}
	asks, err := admissions.CapAsks(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Students/Intake", inertia.Props{
		"intake":    intake,
		"catalogue": programmes,
		"deans":     deans,
		"capAsks":   asks,
		"window":    window,
		"problems":  admissions.Check(intake, date.Today(r)),
		"routes":    models.Routes,
		"today":     date.Today(r),
		"canManage": admissions.MaySetUp(r) == nil,
	})
}

type Form struct {
	Name          string                  `json:"name"`
	NameFr        *string                 `json:"name_fr"`
	OpensOn       *date.Date              `json:"opens_on"`
	ClosesOn      *date.Date              `json:"closes_on"`
	ListDueOn     *date.Date              `json:"list_due_on"`
	LettersBy     *date.Date              `json:"letters_by"`
	AcceptBy      *date.Date              `json:"accept_by"`
	MaxChoices    int16                   `json:"max_choices"`
	FormFee       int64                   `json:"form_fee"`
	AcceptanceFee int64                   `json:"acceptance_fee"`
	Documents     []models.IntakeDocument `json:"documents"`
}

func (Form) Authorize(r *web.Request) error { return admissions.MaySetUp(r) }

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(80)),
		rule.Field(&f.NameFr, rule.Max(80)),
		rule.Field(&f.MaxChoices, rule.Required, rule.Between(int16(1), int16(5))),
		rule.Field(&f.FormFee, rule.Min(int64(0)), rule.Max(int64(1_000_000))),
		rule.Field(&f.AcceptanceFee, rule.Min(int64(0)), rule.Max(int64(5_000_000))),
		rule.Field(&f.Documents, rule.Max(20)),
	)
}

// Update saves the intake's set-up. Once open, only its dates move, and only
// later, so applicants never lose time they were promised.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	intake, err := Find(r)
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{
		"closes_on": form.ClosesOn, "list_due_on": form.ListDueOn, "letters_by": form.LettersBy, "accept_by": form.AcceptBy,
	}
	switch intake.Status {
	case models.IntakeDraft:
		documents, field, message := cleanDocuments(form.Documents)
		if message != "" {
			return web.Invalid(field, message)
		}
		values["name"], values["name_fr"], values["opens_on"] = strings.TrimSpace(form.Name), nonEmpty(form.NameFr), form.OpensOn
		values["max_choices"], values["form_fee"], values["acceptance_fee"] = form.MaxChoices, form.FormFee, form.AcceptanceFee
		values["documents"] = db.NewJSON(documents)
	case models.IntakeOpen:
		for _, moved := range []struct {
			field    string
			was, now *date.Date
		}{
			{"closes_on", intake.ClosesOn, form.ClosesOn}, {"list_due_on", intake.ListDueOn, form.ListDueOn},
			{"letters_by", intake.LettersBy, form.LettersBy}, {"accept_by", intake.AcceptBy, form.AcceptBy},
		} {
			if earlier(moved.was, moved.now) {
				return web.Invalid(moved.field, "While the intake is open, dates can only move later.")
			}
		}
	default:
		return web.Fail(auth.Deny("A closed intake can't change."))
	}

	before := intake
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &intake, values); err != nil {
			return err
		}
		if problems := datesProblems(ctx, intake); problems != nil {
			return problems
		}

		return audit.Record(r.WithContext(ctx), audit.Entry{
			Action: "admission_intake.updated", Subject: &audit.Subject{Type: admissions.Subject, ID: intake.ID},
			Before: before, After: intake,
		})
	})
	var notReady admissions.NotReady
	if errors.As(err, &notReady) {
		return web.Invalid(notReady.Field, notReady.Message)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Destroy discards a draft intake.
func Destroy(r *web.Request) *web.Response {
	if err := admissions.MaySetUp(r); err != nil {
		return web.Fail(err)
	}
	intake, err := Find(r)
	if err != nil {
		return web.Fail(err)
	}
	if intake.Status != models.IntakeDraft {
		return web.Fail(auth.Deny("Only a draft intake can be discarded."))
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Delete(ctx, &intake); err != nil {
			return err
		}

		return audit.Record(r.WithContext(ctx), audit.Entry{
			Action: "admission_intake.discarded", Subject: &audit.Subject{Type: admissions.Subject, ID: intake.ID}, Before: intake,
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/staff/students/admissions")
}

// Find loads the intake in the route with its programmes.
func Find(r *web.Request) (models.AdmissionIntake, error) {
	id, err := strconv.ParseInt(r.PathValue("intake"), 10, 64)
	if err != nil {
		return models.AdmissionIntake{}, &web.Error{Status: 404}
	}

	visible, err := admissions.VisibleIntakes(r)
	if err != nil {
		return models.AdmissionIntake{}, err
	}

	return model.Query[models.AdmissionIntake]().With("academic_year", "programmes.programme.department.faculty", "opened_by").
		Scope(visible).WhereEq("id", id).Sole(r)
}

// datesProblems refuses dates out of order on every save; missing dates
// only matter when opening.
func datesProblems(ctx context.Context, intake models.AdmissionIntake) error {
	for _, p := range admissions.Check(intake, date.Today(ctx)) {
		if p.Step == admissions.StepDates && p.Field != "opens_on" {
			return admissions.NotReady{Problem: p}
		}
	}

	return nil
}

func cleanDocuments(documents []models.IntakeDocument) ([]models.IntakeDocument, string, string) {
	clean := make([]models.IntakeDocument, 0, len(documents))
	keys := map[string]bool{}
	for _, d := range documents {
		d.Label, d.LabelFr = strings.TrimSpace(d.Label), strings.TrimSpace(d.LabelFr)
		if d.Label == "" {
			return nil, "documents", "Every document needs a name."
		}
		if len(d.Label) > 120 || len(d.LabelFr) > 120 {
			return nil, "documents", "Keep document names under 120 characters."
		}
		if d.Key == "" {
			d.Key = keyOf(d.Label)
		}
		if keys[d.Key] {
			return nil, "documents", "Two documents have the same name."
		}
		keys[d.Key] = true
		clean = append(clean, d)
	}

	return clean, "", ""
}

func keyOf(label string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(label) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case b.Len() > 0 && !strings.HasSuffix(b.String(), "_"):
			b.WriteRune('_')
		}
	}

	return strings.Trim(b.String(), "_")
}

func earlier(was, now *date.Date) bool {
	if was == nil {
		return false
	}

	return now == nil || now.Before(*was)
}

func nonEmpty(s *string) *string {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil
	}
	trimmed := strings.TrimSpace(*s)

	return &trimmed
}
