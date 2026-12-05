// Package requestanswers takes admissions' reply or staff-only note in a
// request, with any change of status.
package requestanswers

import (
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/admissions"
	"app/handlers/admissionrequests"
	"app/models"
	"app/uploads"
)

type Form struct {
	Body      string            `json:"body"`
	Internal  bool              `json:"internal"`
	Status    models.HelpStatus `json:"status"`
	InfoDueOn *date.Date        `json:"info_due_on"`
	File      *web.Upload       `json:"file"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body, rule.Max(2000)),
		rule.Field(&f.File, rule.Mimes("pdf", "jpg", "jpeg", "png"), rule.Max(2048)),
	)
}

func (f *Form) Authorize(r *web.Request) error {
	return admissions.MayManage(r)
}

func Store(r *web.Request) *web.Response {
	request, err := admissionrequests.Find(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	answer := admissions.Answer{Body: form.Body, Internal: form.Internal, Status: form.Status, InfoDueOn: form.InfoDueOn}
	if form.File != nil {
		file, err := uploads.Store(r, form.File, "requests/"+strconv.FormatInt(request.ApplicationID, 10))
		if err != nil {
			return web.Fail(err)
		}
		answer.FileID = &file.ID
	}
	if err := admissions.AnswerRequest(r, request, answer); err != nil {
		if answer.FileID != nil {
			uploads.Forget(r, *answer.FileID)
		}
		return web.Fail(err)
	}

	return web.Back()
}
