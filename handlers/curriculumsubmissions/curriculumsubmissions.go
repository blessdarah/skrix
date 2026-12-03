// Package curriculumsubmissions sends a curriculum to its approvers.
package curriculumsubmissions

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/curricula"
	"app/models"
)

type Form struct {
	Comment *string `json:"comment"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Comment, rule.Max(2000)))
}

func Store(r *web.Request) *web.Response {
	curriculum, err := model.FromRoute[models.Curriculum](r, "curriculum")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	err = curricula.Submit(r, curriculum, form.Comment)
	if incomplete, ok := errors.AsType[*curricula.IncompleteError](err); ok {
		return web.Invalid("curriculum", incomplete.Problems[0])
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "submitted")

	return web.Back()
}
