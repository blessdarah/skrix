// Package helprequests lets an applicant ask admissions a question or for a
// correction to their record, and follow each request's conversation.
package helprequests

import (
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/admissions"
	"app/models"
	"app/uploads"
)

// Summary is one of the applicant's requests in their list, with the last
// thing said in it.
type Summary struct {
	models.HelpRequest
	Last *admissions.Message `json:"last"`
}

// Index lists the applicant's requests, open ones first.
func Index(r *web.Request) *web.Response {
	requests, err := model.Query[models.HelpRequest]().WhereEq("user_id", models.CurrentUser(r).ID).
		OrderByRaw("status = 'resolved'").OrderByDesc("created_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	summaries := make([]Summary, len(requests))
	for i, request := range requests {
		thread, _, err := admissions.Thread(r, request, false)
		if err != nil {
			return web.Fail(err)
		}
		admissions.AsApplicantSees(&request)
		summaries[i] = Summary{HelpRequest: request}
		for j := len(thread) - 1; j >= 0; j-- {
			if thread[j].Body != nil {
				summaries[i].Last = &thread[j]
				break
			}
		}
	}
	applications, err := applicationsOf(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Apply/Requests", inertia.Props{"requests": summaries, "canAsk": len(applications) > 0})
}

// Create shows the new request form for the applicant's latest application.
func Create(r *web.Request) *web.Response {
	applications, err := applicationsOf(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(applications) == 0 {
		return web.Redirect("/apply/applications")
	}
	application := applications[0]

	return inertia.Render("Apply/NewRequest", inertia.Props{
		"application": map[string]any{
			"id": application.ID, "number": application.Number, "name": models.CurrentUser(r).Name,
			"date_of_birth": application.DateOfBirth, "intake": application.Intake,
		},
		"phone":     models.CurrentUser(r).Phone,
		"replyDays": admissions.ReplyDays,
	})
}

type Form struct {
	Application    int64           `json:"application"`
	Kind           models.HelpKind `json:"kind"`
	Subject        string          `json:"subject"`
	Field          string          `json:"field"`
	RequestedValue string          `json:"requested_value"`
	Body           string          `json:"body"`
	File           *web.Upload     `json:"file"`
}

func (f *Form) Rules() validation.Rules {
	correction := f.Kind == models.HelpCorrection

	return validation.For(f,
		rule.Field(&f.Application, rule.Required),
		rule.Field(&f.Kind, rule.Required, rule.In(models.HelpKinds...)),
		rule.Field(&f.Subject, rule.When(!correction, rule.Required), rule.Max(120)),
		rule.Field(&f.Field, rule.When(correction, rule.Required, rule.In("name", "date_of_birth"))),
		rule.Field(&f.RequestedValue, rule.When(correction, rule.Required), rule.Max(160),
			rule.When(correction && f.Field == "date_of_birth", rule.DateFormat("2006-01-02"))),
		rule.Field(&f.Body, rule.When(!correction, rule.Required), rule.Max(2000)),
		rule.Field(&f.File, rule.When(correction, rule.Required), rule.Mimes("pdf", "jpg", "jpeg", "png"), rule.Max(2048)),
	)
}

// Store sends the request and shows it, with its tracking number.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	application, err := model.Query[models.Application]().WhereEq("id", form.Application).
		WhereEq("user_id", models.CurrentUser(r).ID).First(r)
	if db.IsNotFound(err) {
		return web.Invalid("application", "Choose one of your applications.")
	} else if err != nil {
		return web.Fail(err)
	}
	sent := admissions.NewRequest{
		Kind: form.Kind, Subject: form.Subject, Field: form.Field, RequestedValue: form.RequestedValue, Body: form.Body,
	}
	var file models.StoredFile
	if form.File != nil {
		if file, err = uploads.Store(r, form.File, "requests/"+strconv.FormatInt(application.ID, 10)); err != nil {
			return web.Fail(err)
		}
		sent.FileID = &file.ID
	}
	request, err := admissions.OpenRequest(r, application, sent)
	if err != nil {
		if file.ID != 0 {
			uploads.Forget(r, file.ID)
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "requestSent")

	return web.Redirect("/apply/requests/" + strconv.FormatInt(request.ID, 10))
}

// Show is one request's conversation and where it stands.
func Show(r *web.Request) *web.Response {
	request, err := FindOwn(r)
	if err != nil {
		return web.Fail(err)
	}
	thread, _, err := admissions.Thread(r, request, false)
	if err != nil {
		return web.Fail(err)
	}

	var handler *string
	if request.AssignedTo != nil {
		handler = &request.AssignedTo.Name
		request.AssignedTo = nil
	}
	admissions.AsApplicantSees(&request)

	return inertia.Render("Apply/Request", inertia.Props{
		"request": request, "handler": handler, "thread": thread, "phone": models.CurrentUser(r).Phone,
		"replyDays": admissions.ReplyDays,
	})
}

// FindOwn is the request in the path, if the signed-in applicant sent it.
func FindOwn(r *web.Request) (models.HelpRequest, error) {
	id, err := strconv.ParseInt(r.PathValue("request"), 10, 64)
	if err != nil {
		return models.HelpRequest{}, auth.DenyAsNotFound()
	}
	request, err := model.Query[models.HelpRequest]().With("application", "assigned_to").
		WhereEq("id", id).WhereEq("user_id", models.CurrentUser(r).ID).First(r)
	if db.IsNotFound(err) {
		return request, auth.DenyAsNotFound()
	}

	return request, err
}

func applicationsOf(r *web.Request) ([]models.Application, error) {
	return model.Query[models.Application]().With("intake.academic_year").
		WhereEq("user_id", models.CurrentUser(r).ID).OrderByDesc("created_at").Get(r)
}
