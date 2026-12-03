// Package scholarshipawards takes back a student's scholarship award.
package scholarshipawards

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
	Reason string `json:"reason"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reason, rule.Required, rule.Max(255)))
}

// Destroy revokes an approved award for the rest of the year.
func Destroy(r *web.Request) *web.Response {
	if err := scholarships.MayDecide(r); err != nil {
		return web.Fail(err)
	}
	scheme, err := scholarships.Find(r)
	if err != nil {
		return web.Fail(err)
	}
	id, err := strconv.ParseInt(r.PathValue("award"), 10, 64)
	if err != nil {
		return web.Fail(&web.Error{Status: http.StatusNotFound})
	}
	award, err := model.Query[models.ScholarshipAward]().WhereEq("id", id).WhereEq("scholarship_scheme_id", scheme.ID).Sole(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := scholarships.Revoke(r, award, form.Reason); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "awardRevoked")

	return web.Back()
}
