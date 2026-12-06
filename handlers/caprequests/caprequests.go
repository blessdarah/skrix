// Package caprequests asks a programme's Dean to raise its cap while an
// intake is set up, so the intake can offer more places on it.
package caprequests

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/admissions"
	"app/handlers/intakes"
	"app/models"
)

type Form struct {
	ProgrammeID  int64   `json:"programme_id"`
	RequestedCap int32   `json:"requested_cap"`
	Reason       *string `json:"reason"`
}

func (Form) Authorize(r *web.Request) error { return admissions.MaySetUp(r) }

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProgrammeID, rule.Required),
		rule.Field(&f.RequestedCap, rule.Required, rule.Between[int32](1, 5000)),
		rule.Field(&f.Reason, rule.Max(1000)),
	)
}

// Store sends the request to the programme's Dean.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	intake, err := intakes.Find(r)
	if err != nil {
		return web.Fail(err)
	}
	if intake.Status != models.IntakeDraft {
		return web.Fail(auth.Deny("Programmes and places are fixed once the intake opens."))
	}
	if _, err := admissions.RequestCap(r, intake, form.ProgrammeID, form.RequestedCap, form.Reason); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "capRequested")

	return web.Back()
}
