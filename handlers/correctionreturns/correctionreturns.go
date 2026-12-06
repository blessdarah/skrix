// Package correctionreturns is the Registrar sending a correction back to
// the officer with what is wrong, leaving the record as it is.
package correctionreturns

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/admissions"
	"app/approvals"
	"app/handlers/admissionrequests"
)

// Form needs a reason, because the officer has to know what to check again.
type Form struct {
	Comment string `json:"comment"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Comment, rule.Required, rule.Max(2000)))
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
	if err := approvals.Return(r, &approval, form.Comment); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "correctionSentBack")

	return web.Redirect(admissions.RequestLink(request))
}
