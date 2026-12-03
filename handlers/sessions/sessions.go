package sessions

import (
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/audit"
	"app/models"
)

// Login takes an email address or a phone number, because many students and
// part-time staff don't use email day to day.
type Login struct {
	Login    string `json:"login" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Login, rule.Required, rule.Max(255)),
		rule.Field(&f.Password, rule.Required),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "login:" + strings.ToLower(form.Login) + "|" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("login", "Too many sign-in attempts. Try again in :seconds seconds."))
		}

		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Login, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		if err := rate.Hit(r, key, limit); err != nil {
			return web.Fail(err)
		}

		return web.Invalid("login", "That email, phone number or password doesn't match our records.")
	}
	if user.Status != models.UserActive {
		return web.Invalid("login", "This account isn't active. Contact the registry to restore it.")
	}

	if err := rate.Clear(r, key); err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, user, form.Remember); err != nil {
		return web.Fail(err)
	}
	if err := audit.Record(r, audit.Entry{Action: "auth.signed_in", Actor: user}); err != nil {
		return web.Fail(err)
	}

	home, err := access.Home(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntended(home)
}

func Destroy(r *web.Request) *web.Response {
	if err := audit.Record(r, audit.Entry{Action: "auth.signed_out"}); err != nil {
		return web.Fail(err)
	}
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.RedirectRoute("login")
}
