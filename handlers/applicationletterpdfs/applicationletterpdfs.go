// Package applicationletterpdfs is the decision letter an applicant was
// sent, as a PDF to download, keep and hand to a bank or embassy.
package applicationletterpdfs

import (
	"bytes"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/admissions"
)

// Show downloads the letter in English and French, with its verification
// code and QR code.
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
	var pdf bytes.Buffer
	if err := admissions.LetterPDF(r, &pdf, application, *outcome.Letter); err != nil {
		return web.Fail(err)
	}

	return web.Attachment(strings.ReplaceAll(outcome.Letter.Reference, "/", "-")+".pdf", &pdf)
}
