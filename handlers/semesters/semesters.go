package semesters

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/audit"
	"app/models"
)

type Form struct {
	Number   int16     `json:"number"`
	Name     string    `json:"name"`
	StartsOn date.Date `json:"starts_on"`
	EndsOn   date.Date `json:"ends_on"`
}

func (Form) Authorize(r *web.Request) error {
	return auth.Authorize(r, access.CanUniversityWide(r, models.Foundation, models.Enter))
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Number, rule.Required, rule.Between(1, 3)),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.StartsOn, rule.Required),
		rule.Field(&f.EndsOn, rule.Required, rule.After(&f.StartsOn)),
	)
}

func Store(r *web.Request) *web.Response {
	year, err := model.FromRoute[models.AcademicYear](r, "year")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if invalid := withinYear(year, form); invalid != nil {
		return invalid
	}

	taken, err := model.Query[models.Semester]().WhereEq("academic_year_id", year.ID).WhereEq("number", form.Number).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Invalid("number", "This year already has a semester with that number.")
	}

	semester := models.Semester{AcademicYearID: year.ID, Number: form.Number, Name: form.Name, StartsOn: form.StartsOn, EndsOn: form.EndsOn}
	if err := model.Create(r, &semester); err != nil {
		return web.Fail(err)
	}

	if err := audit.Record(r, audit.Entry{Action: "semester.created", Subject: &audit.Subject{Type: "semester", ID: semester.ID}, After: semester}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	semester, err := model.FromRoute[models.Semester](r, "semester")
	if err != nil {
		return web.Fail(err)
	}
	year, err := model.Find[models.AcademicYear](r, semester.AcademicYearID)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if invalid := withinYear(year, form); invalid != nil {
		return invalid
	}

	before := semester
	if err := model.Update(r, &semester, db.Values{"number": form.Number, "name": form.Name, "starts_on": form.StartsOn, "ends_on": form.EndsOn}); err != nil {
		return web.Fail(err)
	}

	if err := audit.Record(r, audit.Entry{Action: "semester.updated", Subject: &audit.Subject{Type: "semester", ID: semester.ID}, Before: before, After: semester}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func withinYear(year models.AcademicYear, form Form) *web.Response {
	if form.StartsOn.Before(year.StartsOn) {
		return web.Invalid("starts_on", "A semester can't start before its academic year.")
	}
	if form.EndsOn.After(year.EndsOn) {
		return web.Invalid("ends_on", "A semester can't end after its academic year.")
	}

	return nil
}
