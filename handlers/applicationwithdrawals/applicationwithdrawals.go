// Package applicationwithdrawals lets an applicant withdraw a submitted
// application.
package applicationwithdrawals

import (
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/admissions"
)

type Form struct {
	Reason string `json:"reason"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reason, rule.Max(200)))
}

// Store withdraws the application.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	application, err := admissions.FindOwn(r)
	if err != nil {
		return web.Fail(err)
	}
	if _, err := admissions.Withdraw(r, application, form.Reason); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "applicationWithdrawn")

	return web.Redirect("/apply/applications/" + strconv.FormatInt(application.ID, 10))
}
