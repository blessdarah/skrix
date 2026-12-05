// Package applicationoffers is where an admitted applicant takes up their
// place: accept and pay, decline, or read why the offer ended.
package applicationoffers

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/admissions"
	"app/models"
)

// Show is the offer in whatever state it is in. While an acceptance fee
// prompt waits on the phone, each visit asks the provider about it, so the
// page the applicant keeps open notices the payment.
func Show(r *web.Request) *web.Response {
	application, err := admissions.FindOwn(r)
	if err != nil {
		return web.Fail(err)
	}
	outcome, err := admissions.OutcomeOf(r, application)
	if err != nil {
		return web.Fail(err)
	}
	if outcome.Offer == nil {
		return web.Fail(auth.DenyAsNotFound())
	}
	if admissions.Waiting(*outcome.Offer) {
		if err := admissions.CheckOffer(r, *outcome.Offer); err != nil {
			return web.Fail(err)
		}
		if outcome, err = admissions.OutcomeOf(r, application); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Apply/Offer", inertia.Props{
		"application": application,
		"applicant":   models.CurrentUser(r),
		"outcome":     outcome,
		"now":         date.Now(r),
	})
}
