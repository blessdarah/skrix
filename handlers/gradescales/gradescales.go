// Package gradescales is the grade scale editor: the bands of the academic
// rules, edited on their own page with a live preview, and saved with the
// rest of the rules.
package gradescales

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/access"
	"app/handlers/academicrules"
	"app/models"
)

func Edit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, access.CanUniversityWide(r, models.Foundation, models.Enter)); err != nil {
		return web.Fail(err)
	}

	props, err := academicrules.Current(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Academics/GradeScale", props)
}
