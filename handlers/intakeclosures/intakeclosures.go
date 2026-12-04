// Package intakeclosures closes an open intake before its closing day.
package intakeclosures

import (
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
	if _, err := admissions.Close(r, intake, r); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "intakeClosed")

	return web.Back()
}
