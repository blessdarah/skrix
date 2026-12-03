package access

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

// Staff keeps students out of the staff portal. Roles such as student hold
// View on some domains for their own records, which must not open staff
// pages that show other people's work, such as approval comments.
type Staff struct{}

func (Staff) Handle(r *web.Request, next web.Next) *web.Response {
	active, err := Active(r)
	if err != nil {
		return web.Fail(err)
	}
	if active != nil && active.ScopeType == models.ScopeSelf {
		return web.Fail(auth.Deny("The staff portal is for staff roles."))
	}

	return next(r)
}
