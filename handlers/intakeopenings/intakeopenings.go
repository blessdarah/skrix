// Package intakeopenings opens a draft intake to applicants.
package intakeopenings

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/admissions"
	"app/handlers/intakes"
)

func Store(r *web.Request) *web.Response {
	if err := admissions.MayManage(r); err != nil {
		return web.Fail(err)
	}
	intake, err := intakes.Find(r)
	if err != nil {
		return web.Fail(err)
	}

	_, err = admissions.Open(r, intake)
	var notReady admissions.NotReady
	if errors.As(err, &notReady) {
		return web.Invalid(notReady.Field, notReady.Message)
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "intakeOpened")

	return web.Back()
}
