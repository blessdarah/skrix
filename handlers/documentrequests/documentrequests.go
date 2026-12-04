// Package documentrequests lets admissions staff ask an applicant for a
// clearer copy of a document.
package documentrequests

import (
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/admissions"
)

type Form struct {
	Note  string     `json:"note"`
	DueOn *date.Date `json:"due_on"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Note, rule.Required, rule.Max(300)),
		rule.Field(&f.DueOn, rule.Required),
	)
}

// Store asks for a clearer copy of one document by a date.
func Store(r *web.Request) *web.Response {
	application, err := admissions.Find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := admissions.MayManage(r); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	id, _ := strconv.ParseInt(r.PathValue("document"), 10, 64)
	if err := admissions.RequestCopy(r, application, id, strings.TrimSpace(form.Note), *form.DueOn); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "copyRequested")

	return web.Back()
}
