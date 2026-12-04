// Package admissionlistreturns is the Dean sending a faculty's admission list
// back to admissions with what to change.
package admissionlistreturns

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/admissions"
	"app/approvals"
)

// Form needs a reason, because admissions has to know what to change.
type Form struct {
	Comment string `json:"comment"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Comment, rule.Required, rule.Max(2000)))
}

func Store(r *web.Request) *web.Response {
	list, err := admissions.FindList(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	request, err := admissions.ListRequest(r, list)
	if err != nil {
		return web.Fail(err)
	}
	if err := approvals.Return(r, &request, form.Comment); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "list.returned")

	return web.Redirect(admissions.ListLink(list))
}
