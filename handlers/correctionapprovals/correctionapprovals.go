// Package correctionapprovals is the Registrar approving a correction, which
// changes the applicant's record and resolves the request.
package correctionapprovals

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/admissions"
	"app/approvals"
	"app/handlers/admissionrequests"
)

type Form struct {
	Comment *string `json:"comment"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Comment, rule.Max(2000)))
}

func Store(r *web.Request) *web.Response {
	request, err := admissionrequests.Find(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	approval, err := admissions.CorrectionApproval(r, request)
	if err != nil {
		return web.Fail(err)
	}
	if err := approvals.Approve(r, &approval, form.Comment); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "correctionApproved")

	return web.Redirect(admissions.RequestLink(request))
}
