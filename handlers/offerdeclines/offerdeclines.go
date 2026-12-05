// Package offerdeclines lets an admitted applicant give up their place.
package offerdeclines

import (
	"strconv"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/admissions"
)

type Form struct {
	Reason string `json:"reason"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reason, rule.Max(300)))
}

// Store declines the offer, which can't be undone.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	application, err := admissions.FindOwn(r)
	if err != nil {
		return web.Fail(err)
	}
	var reason *string
	if trimmed := strings.TrimSpace(form.Reason); trimmed != "" {
		reason = &trimmed
	}
	if err := admissions.DeclineOffer(r, application, reason); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/apply/applications/" + strconv.FormatInt(application.ID, 10) + "/offer")
}
