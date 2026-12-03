package home

import (
	"go.laravel.com/web"

	"app/access"
	"app/models"
)

// Show sends a signed-in user to their portal, so links and guest-only pages
// have one place to point at.
func Show(r *web.Request) *web.Response {
	home, err := access.Home(r, r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(home)
}
