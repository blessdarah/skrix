// Package offeracceptances accepts an offer that has no acceptance fee.
package offeracceptances

import (
	"strconv"

	"go.laravel.com/web"

	"app/admissions"
)

// Store takes up a place that costs nothing to accept.
func Store(r *web.Request) *web.Response {
	application, err := admissions.FindOwn(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := admissions.AcceptOffer(r, application); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/apply/applications/" + strconv.FormatInt(application.ID, 10) + "/offer")
}
