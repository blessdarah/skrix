// Package requestcorrections is an officer sending a checked correction for
// approval, with the note that goes on the applicant's record.
package requestcorrections

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/admissions"
	"app/handlers/admissionrequests"
)

// Form needs the officer to confirm they checked the documents.
type Form struct {
	Checked    bool   `json:"checked"`
	RecordNote string `json:"record_note"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Checked, rule.Accepted),
		rule.Field(&f.RecordNote, rule.Required, rule.Max(1000)),
	)
}

func (f *Form) Authorize(r *web.Request) error {
	return admissions.MayManage(r)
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
	if err := admissions.SendCorrection(r, request, form.RecordNote); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "correctionSent")

	return web.Redirect(admissions.RequestLink(request))
}
