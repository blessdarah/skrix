package departments

import (
	"go.laravel.com/auth"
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
	FacultyID int64   `json:"faculty_id"`
	Code      string  `json:"code" transform:"uppercase"`
	Name      string  `json:"name"`
	NameFr    *string `json:"name_fr"`
}

func (Form) Authorize(r *web.Request) error {
	return auth.Authorize(r, access.CanUniversityWide(r, models.Foundation, models.Enter))
}

func (f *Form) Rules(r *web.Request) (validation.Rules, error) {
	unique := model.Unique[models.Department]("code")
	if id := r.PathValue("department"); id != "" {
		unique = unique.Ignore(id)
	}

	return validation.For(f,
		rule.Field(&f.FacultyID, rule.Required, model.Exists[models.Faculty]()),
		rule.Field(&f.Code, rule.Required, rule.Max(20), rule.AlphaDash, unique),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.NameFr, rule.Max(255)),
	), nil
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	department := models.Department{FacultyID: form.FacultyID, Code: form.Code, Name: form.Name, NameFr: form.NameFr}
	if err := model.Create(r, &department); err != nil {
		return web.Fail(err)
	}

	if err := audit.Record(r, audit.Entry{Action: "department.created", Subject: &audit.Subject{Type: "department", ID: department.ID}, After: department}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	department, err := model.FromRoute[models.Department](r, "department")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	before := department
	err = model.Update(r, &department, db.Values{"faculty_id": form.FacultyID, "code": form.Code, "name": form.Name, "name_fr": form.NameFr})
	if err != nil {
		return web.Fail(err)
	}

	if err := audit.Record(r, audit.Entry{Action: "department.updated", Subject: &audit.Subject{Type: "department", ID: department.ID}, Before: before, After: department}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
