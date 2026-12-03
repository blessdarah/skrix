// Package scholarshipschemesubmissions sends a scholarship scheme to the
// Vice-Chancellor.
package scholarshipschemesubmissions

import (
	"net/http"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/scholarships"
)

type Form struct {
	Comment *string `json:"comment"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Comment, rule.Max(2000)))
}

func Store(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("scheme"), 10, 64)
	if err != nil {
		return web.Fail(&web.Error{Status: http.StatusNotFound})
	}
	scheme, err := model.Query[models.ScholarshipScheme]().WhereEq("id", id).Sole(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := scholarships.Submit(r, scheme, form.Comment); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "schemeSubmitted")

	return web.Back()
}
