package inboxreturns

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/approvals"
	"app/models"
)

// Return needs a reason, because the submitter has to know what to change.
type Return struct {
	Comment string `json:"comment"`
}

func (f *Return) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Comment, rule.Required, rule.Max(2000)))
}

func Store(r *web.Request) *web.Response {
	request, err := model.FromRoute[models.ApprovalRequest](r, "request")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Return]()
	if err != nil {
		return web.Fail(err)
	}

	if err := approvals.Return(r, &request, form.Comment); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "returned")

	return web.RedirectRoute("staff.inbox")
}
