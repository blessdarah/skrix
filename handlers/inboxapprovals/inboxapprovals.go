package inboxapprovals

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/approvals"
	"app/models"
)

type Decision struct {
	Comment *string `json:"comment"`
}

func (f *Decision) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Comment, rule.Max(2000)))
}

func Store(r *web.Request) *web.Response {
	request, err := model.FromRoute[models.ApprovalRequest](r, "request")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Decision]()
	if err != nil {
		return web.Fail(err)
	}

	if err := approvals.Approve(r, &request, form.Comment); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "approved")

	return web.RedirectRoute("staff.inbox")
}
