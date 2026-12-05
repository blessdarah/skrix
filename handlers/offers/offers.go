// Package offers is the Offers board: how each programme's places in an
// intake are being taken up.
package offers

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/admissions"
)

type Filter struct {
	Intake int64 `json:"intake"`
}

// Index shows every programme's places, offers accepted, still pending,
// declined, held by lapsed offers and open again, for one intake.
func Index(r *web.Request) *web.Response {
	if err := admissions.MayView(r); err != nil {
		return web.Fail(err)
	}
	filter, err := r.Query[Filter]()
	if err != nil {
		return web.Fail(err)
	}
	intakes, intake, err := admissions.IntakesWithOffers(r, filter.Intake)
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{"intakes": intakes, "intake": intake, "programmes": []admissions.Standing{}, "today": date.Today(r)}
	if intake != nil {
		if props["programmes"], err = admissions.StandingsIn(r, intake.ID); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Students/Offers", props)
}
