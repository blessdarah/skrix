// Package applicationchoices saves step 2 of the application form: the
// programmes asked for, in order of preference.
package applicationchoices

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/admissions"
	"app/audit"
	"app/models"
)

type Form struct {
	Choices []int64 `json:"choices"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Choices, rule.Max(5)))
}

// Update replaces the choices, ranked in the order given.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	application, err := admissions.FindOwn(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := admissions.Editable(r, application); err != nil {
		return web.Fail(err)
	}
	if field, message := admissions.CheckChoices(*application.Intake, form.Choices); field != "" {
		return web.Invalid(field, message)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := model.Query[models.ApplicationChoice]().WhereEq("application_id", application.ID).Delete(ctx); err != nil {
			return err
		}
		for i, id := range form.Choices {
			choice := models.ApplicationChoice{ApplicationID: application.ID, Rank: int16(i + 1), ProgrammeID: id}
			if err := model.Create(ctx, &choice); err != nil {
				return err
			}
		}

		return audit.Record(r.WithContext(ctx), audit.Entry{
			Action: "application.choices_set", Subject: &audit.Subject{Type: admissions.ApplicationSubject, ID: application.ID},
			After: form.Choices,
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
