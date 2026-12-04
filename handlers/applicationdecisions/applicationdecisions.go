// Package applicationdecisions is the applicant's decision page, once the
// Dean has approved their faculty's admission list.
package applicationdecisions

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/admissions"
	"app/models"
)

// Show is the published outcome: the offer and what comes next, the place on
// the waiting list, or why there's no place.
func Show(r *web.Request) *web.Response {
	application, err := admissions.FindOwn(r)
	if err != nil {
		return web.Fail(err)
	}
	outcome, err := admissions.OutcomeOf(r, application)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Apply/Decision", inertia.Props{
		"application": application,
		"applicant":   models.CurrentUser(r),
		"outcome":     outcome,
		"today":       date.Today(r),
	})
}
