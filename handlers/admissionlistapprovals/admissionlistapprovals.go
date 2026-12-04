// Package admissionlistapprovals is the Dean approving a faculty's admission
// list, which publishes its decisions.
package admissionlistapprovals

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/admissions"
	"app/approvals"
)

type Form struct {
	Comment *string `json:"comment"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Comment, rule.Max(2000)))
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
	if err := approvals.Approve(r, &request, form.Comment); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "list.approved")

	return web.Redirect(admissions.ListLink(list))
}
