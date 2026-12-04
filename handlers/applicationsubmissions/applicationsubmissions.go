// Package applicationsubmissions sends a finished application to admissions.
package applicationsubmissions

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/admissions"
)

func Store(r *web.Request) *web.Response {
	application, err := admissions.FindOwn(r)
	if err != nil {
		return web.Fail(err)
	}
	_, err = admissions.Submit(r, application)
	var notReady admissions.NotReady
	if errors.As(err, &notReady) {
		return web.Invalid(notReady.Field, notReady.Message)
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "applicationSubmitted")

	return web.Back()
}
