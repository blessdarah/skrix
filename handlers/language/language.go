package language

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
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

	if user := models.CurrentUser(r); user != nil && user.Locale != choice.Locale {
		if err := model.Update(r, user, db.Values{"locale": choice.Locale}); err != nil {
			return web.Fail(err)
		}
	}

	return web.Back()
}
