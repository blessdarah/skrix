// Package feestructuresubmissions sends a fee structure to the
// Vice-Chancellor.
package feestructuresubmissions

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/fees"
)

type Form struct {
	InvoicesOn date.Date `json:"invoices_on"`
	Comment    *string   `json:"comment"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.InvoicesOn, rule.Required),
		rule.Field(&f.Comment, rule.Max(2000)),
	)
}

func Store(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("structure"), 10, 64)
	if err != nil {
		return web.Fail(&web.Error{Status: http.StatusNotFound})
	}
	visible, err := fees.Visible(r)
	if err != nil {
		return web.Fail(err)
	}
	structure, err := visible.WhereEq("id", id).Sole(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	err = fees.Submit(r, structure, form.InvoicesOn, form.Comment)
	if incomplete, ok := errors.AsType[*fees.IncompleteError](err); ok {
		return web.Invalid("structure", incomplete.Problems[0].Message)
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "submitted")

	return web.Back()
}
