// Package documentverifications lets admissions staff mark an applicant's
// document as checked.
package documentverifications

import (
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/admissions"
)

// Store verifies one document on the application.
func Store(r *web.Request) *web.Response {
	if err := admissions.MayManage(r); err != nil {
		return web.Fail(err)
	}
	application, err := admissions.Find(r)
	if err != nil {
		return web.Fail(err)
	}
	id, _ := strconv.ParseInt(r.PathValue("document"), 10, 64)
	if err := admissions.VerifyDocument(r, application, id); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "documentVerified")

	return web.Back()
}
