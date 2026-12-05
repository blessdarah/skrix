// Package waitlistoffers offers a programme's open places to the next
// applicants on its waiting list.
package waitlistoffers

import (
	"net/http"
	"slices"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/admissions"
	"app/models"
)

type Form struct {
	Intake int64 `json:"intake"`
	Count  int   `json:"count"`
}

func (Form) Authorize(r *web.Request) error { return admissions.MayManage(r) }

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Intake, rule.Required, model.Exists[models.AdmissionIntake]("id")),
		rule.Field(&f.Count, rule.Required, rule.Min(1), rule.Max(100)),
	)
}

// Store sends offers, each open for 72 hours, to the next applicants on the
// waiting list.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	programmeID, err := strconv.ParseInt(r.PathValue("programme"), 10, 64)
	if err != nil {
		return web.Fail(&web.Error{Status: http.StatusNotFound})
	}
	standings, err := admissions.StandingsIn(r, form.Intake)
	if err != nil {
		return web.Fail(err)
	}
	if !slices.ContainsFunc(standings, func(s admissions.Standing) bool { return s.ProgrammeID == programmeID }) {
		return web.Fail(&web.Error{Status: http.StatusNotFound})
	}
	if _, err := admissions.OfferWaitlist(r, form.Intake, programmeID, form.Count); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "waitlistOffered")

	return web.Back()
}
