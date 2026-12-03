// Package scholarshipnominationdecisions records the Bursar's decision on a
// nomination batch.
package scholarshipnominationdecisions

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/scholarshipnominations"
	"app/scholarships"
)

type Form struct {
	Approve []int64 `json:"approve"`
	Comment *string `json:"comment"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Approve, rule.Max(500)),
		rule.Field(&f.Comment, rule.Max(2000)),
	)
}

// Store approves the chosen awards and returns the rest to the nominator.
func Store(r *web.Request) *web.Response {
	if err := scholarships.MayDecide(r); err != nil {
		return web.Fail(err)
	}
	scheme, err := scholarships.Find(r)
	if err != nil {
		return web.Fail(err)
	}
	nomination, err := scholarshipnominations.Find(r, scheme)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	err = scholarships.Decide(r, nomination, form.Approve, form.Comment)
	switch {
	case errors.Is(err, scholarships.ErrOverBudget):
		return web.Invalid("approve", "These awards cost more than the budget left. Approve fewer or raise the cap.")
	case errors.Is(err, scholarships.ErrDecided):
		return web.Invalid("approve", "This nomination is already decided.")
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "nominationDecided")

	return web.Back()
}
