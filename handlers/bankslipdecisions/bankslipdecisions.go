// Package bankslipdecisions records the bursary confirming or rejecting a
// bank slip.
package bankslipdecisions

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/payments"
)

type Form struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Decision, rule.Required, rule.In("confirm", "reject")),
		rule.Field(&f.Reason, rule.Max(500)),
	)
}

func Store(r *web.Request) *web.Response {
	if err := payments.MayReview(r); err != nil {
		return web.Fail(err)
	}
	slip, err := model.FromRoute[models.BankSlip](r, "slip")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Decision == "reject" && strings.TrimSpace(form.Reason) == "" {
		return web.Invalid("reason", "Tell the student why the slip is rejected.")
	}

	if form.Decision == "confirm" {
		err = payments.Confirm(r, slip)
	} else {
		err = payments.Reject(r, slip, form.Reason)
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "slip."+form.Decision)

	return web.Back()
}
