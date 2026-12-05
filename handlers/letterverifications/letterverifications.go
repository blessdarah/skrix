// Package letterverifications is the public page where anyone holding a
// decision letter confirms it is genuine with the code printed on it.
package letterverifications

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/admissions"
)

type Query struct {
	Code string `json:"code"`
}

// Index asks for a code, and sends one typed in to its letter.
func Index(r *web.Request) *web.Response {
	query, err := r.Query[Query]()
	if err != nil {
		return web.Fail(err)
	}
	if code := admissions.NormalizeCode(query.Code); code != "" {
		return web.Redirect("/verify/" + code)
	}

	return inertia.Render("Verify/Index", inertia.Props{})
}

// Show is the letter a code was printed on, or says no letter has it.
func Show(r *web.Request) *web.Response {
	code := r.PathValue("code")
	letter, err := admissions.VerifyLetter(r, code)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Verify/Show", inertia.Props{"code": code, "letter": letter})
}
