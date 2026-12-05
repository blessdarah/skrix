// Package applicationletters is the decision letter an applicant was sent,
// to read in English or French and print.
package applicationletters

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/admissions"
)

type Query struct {
	Locale string `json:"locale"`
}

// Show is the letter, in the language it was sent in unless the other is
// asked for.
func Show(r *web.Request) *web.Response {
	application, err := admissions.FindOwn(r)
	if err != nil {
		return web.Fail(err)
	}
	outcome, err := admissions.OutcomeOf(r, application)
	if err != nil {
		return web.Fail(err)
	}
	if outcome.Letter == nil {
		return web.Fail(auth.DenyAsNotFound())
	}
	query, err := r.Query[Query]()
	if err != nil {
		return web.Fail(err)
	}
	if query.Locale != "en" && query.Locale != "fr" {
		query.Locale = outcome.Letter.Locale
	}
	letter, err := admissions.LetterIn(r, application, *outcome.Letter, query.Locale)
	if err != nil {
		return web.Fail(err)
	}

	verify := admissions.VerifyURL(r, outcome.Letter.VerificationCode)
	qr, size, err := admissions.QRPath(verify)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Apply/Letter", inertia.Props{
		"application":  application,
		"outcome":      outcome,
		"letter":       letter,
		"language":     query.Locale,
		"verification": map[string]any{"code": outcome.Letter.VerificationCode, "site": admissions.VerifySite(r), "qr": qr, "size": size},
	})
}
