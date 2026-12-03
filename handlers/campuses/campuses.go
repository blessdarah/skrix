package campuses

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
	Code string  `json:"code" transform:"uppercase"`
	Name string  `json:"name"`
	City *string `json:"city"`
}

func (Form) Authorize(r *web.Request) error {
	return auth.Authorize(r, access.CanUniversityWide(r, models.Foundation, models.Enter))
}

func (f *Form) Rules(r *web.Request) (validation.Rules, error) {
	unique := model.Unique[models.Campus]("code")
	if id := r.PathValue("campus"); id != "" {
		unique = unique.Ignore(id)
	}

	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(10), rule.AlphaNum, unique),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.City, rule.Max(255)),
	), nil
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	campus := models.Campus{Code: form.Code, Name: form.Name, City: form.City}
	if err := model.Create(r, &campus); err != nil {
		return web.Fail(err)
	}

	if err := audit.Record(r, audit.Entry{Action: "campus.created", Subject: &audit.Subject{Type: "campus", ID: campus.ID}, After: campus}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	campus, err := model.FromRoute[models.Campus](r, "campus")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	before := campus
	if err := model.Update(r, &campus, db.Values{"code": form.Code, "name": form.Name, "city": form.City}); err != nil {
		return web.Fail(err)
	}

	if err := audit.Record(r, audit.Entry{Action: "campus.updated", Subject: &audit.Subject{Type: "campus", ID: campus.ID}, Before: before, After: campus}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
