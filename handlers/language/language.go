package language

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/support/locale"
)

type Choice struct {
	Locale string `json:"locale"`
}

func (f *Choice) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Locale, rule.Required, rule.In(locale.Supported...)),
	)
}

func Update(r *web.Request) *web.Response {
	choice, err := r.Validate[Choice]()
	if err != nil {
		return web.Fail(err)
	}

	locale.Remember(r, choice.Locale)

	return web.Back()
}
