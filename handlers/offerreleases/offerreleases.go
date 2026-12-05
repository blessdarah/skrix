// Package offerreleases gives the places held by lapsed offers back to
// their programme.
package offerreleases

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/admissions"
)

type Form struct {
	Offers []int64 `json:"offers"`
}

func (Form) Authorize(r *web.Request) error { return admissions.MayManage(r) }

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Offers, rule.Required, rule.Max(100)))
}

// Store releases the places of the lapsed offers chosen.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := admissions.ReleaseOffers(r, form.Offers); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "offersReleased")

	return web.Back()
}
