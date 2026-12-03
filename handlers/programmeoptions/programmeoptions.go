package programmeoptions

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
	Code   string  `json:"code" transform:"uppercase"`
	Name   string  `json:"name"`
	NameFr *string `json:"name_fr"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(20), rule.AlphaDash),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.NameFr, rule.Max(255)),
	)
}

func Store(r *web.Request) *web.Response {
	programme, err := model.FromRoute[models.Programme](r, "programme")
	if err != nil {
		return web.Fail(err)
	}
	if err := mayChange(r, programme); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if taken, err := codeTaken(r, programme.ID, form.Code, 0); err != nil || taken {
		if err != nil {
			return web.Fail(err)
		}
		return web.Invalid("code", "This programme already has an option with that code.")
	}

	option := models.ProgrammeOption{ProgrammeID: programme.ID, Code: form.Code, Name: form.Name, NameFr: form.NameFr}
	if err := model.Create(r, &option); err != nil {
		return web.Fail(err)
	}
	if err := audit.Record(r, audit.Entry{Action: "programme_option.created", Subject: &audit.Subject{Type: "programme_option", ID: option.ID}, After: option}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	option, err := model.FromRoute[models.ProgrammeOption](r, "option")
	if err != nil {
		return web.Fail(err)
	}
	programme, err := model.Find[models.Programme](r, option.ProgrammeID)
	if err != nil {
		return web.Fail(err)
	}
	if err := mayChange(r, programme); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if taken, err := codeTaken(r, programme.ID, form.Code, option.ID); err != nil || taken {
		if err != nil {
			return web.Fail(err)
		}
		return web.Invalid("code", "This programme already has an option with that code.")
	}

	before := option
	if err := model.Update(r, &option, db.Values{"code": form.Code, "name": form.Name, "name_fr": form.NameFr}); err != nil {
		return web.Fail(err)
	}
	if err := audit.Record(r, audit.Entry{Action: "programme_option.updated", Subject: &audit.Subject{Type: "programme_option", ID: option.ID}, Before: before, After: option}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func mayChange(r *web.Request, programme models.Programme) error {
	department, err := model.Find[models.Department](r, programme.DepartmentID)
	if err != nil {
		return err
	}

	return auth.Authorize(r, access.CanInDepartment(r, models.Foundation, models.Enter, department))
}

func codeTaken(r *web.Request, programmeID int64, code string, except int64) (bool, error) {
	return model.Query[models.ProgrammeOption]().
		WhereEq("programme_id", programmeID).
		WhereEq("code", code).
		WhereNe("id", except).
		Exists(r)
}
