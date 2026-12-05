// Package helpreplies takes an applicant's reply in one of their requests.
package helpreplies

import (
	"strconv"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/admissions"
	"app/handlers/helprequests"
	"app/uploads"
)

type Form struct {
	Body string      `json:"body"`
	File *web.Upload `json:"file"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body, rule.When(f.File == nil, rule.Required), rule.Max(2000)),
		rule.Field(&f.File, rule.Mimes("pdf", "jpg", "jpeg", "png"), rule.Max(2048)),
	)
}

func Store(r *web.Request) *web.Response {
	request, err := helprequests.FindOwn(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	var fileID *int64
	if form.File != nil {
		file, err := uploads.Store(r, form.File, "requests/"+strconv.FormatInt(request.ApplicationID, 10))
		if err != nil {
			return web.Fail(err)
		}
		fileID = &file.ID
	}
	if err := admissions.ReplyToRequest(r, request, form.Body, fileID); err != nil {
		if fileID != nil {
			uploads.Forget(r, *fileID)
		}
		return web.Fail(err)
	}

	return web.Redirect("/apply/requests/" + strconv.FormatInt(request.ID, 10))
}
