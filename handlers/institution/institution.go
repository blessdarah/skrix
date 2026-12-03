package institution

import (
	"slices"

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
	"app/support/locale"
	"app/support/matricule"
)

type Settings struct {
	Name            string   `json:"name"`
	ShortName       string   `json:"short_name" transform:"uppercase"`
	Languages       []string `json:"languages"`
	DefaultLocale   string   `json:"default_locale"`
	MatriculeFormat string   `json:"matricule_format"`
	Modules         []string `json:"modules"`
	Complete        bool     `json:"complete"`
}

func (Settings) Authorize(r *web.Request) error {
	return auth.Authorize(r, access.CanUniversityWide(r, models.Foundation, models.Enter))
}

func (f *Settings) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.ShortName, rule.Required, rule.Max(20), rule.AlphaNum),
		rule.Field(&f.Languages, rule.Required, rule.Each(rule.In(locale.Supported...), rule.Distinct)),
		rule.Field(&f.DefaultLocale, rule.Required, rule.In(f.Languages...)),
		rule.Field(&f.MatriculeFormat, rule.Required, rule.Max(60)),
		rule.Field(&f.Modules, rule.Each(rule.In(models.Modules...), rule.Distinct)),
	)
}

func Edit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, access.CanUniversityWide(r, models.Foundation, models.Enter)); err != nil {
		return web.Fail(err)
	}

	institution, err := models.CurrentInstitution(r)
	if err != nil {
		return web.Fail(err)
	}
	campuses, err := model.Query[models.Campus]().OrderBy("code").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Setup/Institution", inertia.Props{
		"institution": institution,
		"campuses":    campuses,
		"modules":     models.Modules,
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Settings]()
	if err != nil {
		return web.Fail(err)
	}
	if err := matricule.Check(form.MatriculeFormat); err != nil {
		return web.Invalid("matricule_format", err.Error())
	}

	before, err := models.CurrentInstitution(r)
	if err != nil {
		return web.Fail(err)
	}

	after := before
	after.Name = form.Name
	after.ShortName = form.ShortName
	after.Languages = db.NewJSON(form.Languages)
	after.DefaultLocale = form.DefaultLocale
	after.MatriculeFormat = form.MatriculeFormat
	after.Modules = db.NewJSON(ordered(form.Modules))
	if form.Complete && after.SetupCompletedAt == nil {
		after.SetupCompletedAt = new(date.Now(r))
	}

	if before.ID == 0 {
		err = model.Create(r, &after)
	} else {
		err = model.Save(r, &after)
	}
	if err != nil {
		return web.Fail(err)
	}

	err = audit.Record(r, audit.Entry{
		Action:  "institution.updated",
		Subject: &audit.Subject{Type: "institution", ID: after.ID},
		Before:  before,
		After:   after,
	})
	if err != nil {
		return web.Fail(err)
	}

	if form.Complete && before.SetupCompletedAt == nil {
		inertia.Flash(r, "status", "setupComplete")
		return web.RedirectRoute("staff.home")
	}

	return web.Back()
}

// ordered keeps modules in rail order, whatever order the form sent them.
func ordered(chosen []string) []string {
	modules := make([]string, 0, len(chosen))
	for _, module := range models.Modules {
		if slices.Contains(chosen, module) {
			modules = append(modules, module)
		}
	}

	return modules
}
