// Package admissionlettertests sends admissions staff a test copy of a
// decision letter, as one applicant on the list would get it.
package admissionlettertests

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/notification"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/admissions"
	"app/models"
)

type Form struct {
	Application int64  `json:"application"`
	Locale      string `json:"locale"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Application, rule.Required),
		rule.Field(&f.Locale, rule.Required, rule.In("en", "fr")),
	)
}

// Store emails the letter to the person asking, marked as a test.
func Store(r *web.Request) *web.Response {
	list, err := admissions.ApprovedList(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	application, err := model.Query[models.Application]().With("user", "decision_programme").
		WhereEq("id", form.Application).WhereEq("admission_list_id", list.ID).WhereIn("status", admissions.Outcomes).First(r)
	if err != nil {
		return web.Fail(auth.DenyAsNotFound())
	}
	letter, err := admissions.LetterFor(r, list, application, form.Locale)
	if err != nil {
		return web.Fail(err)
	}
	if err := notification.Queue(r, admissions.LetterNotice{Letter: letter, Email: true, Test: true}, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "letters.test")

	return web.Back()
}
