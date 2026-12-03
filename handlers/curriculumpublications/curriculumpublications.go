// Package curriculumpublications publishes an approved curriculum.
package curriculumpublications

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/curricula"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	curriculum, err := model.FromRoute[models.Curriculum](r, "curriculum")
	if err != nil {
		return web.Fail(err)
	}

	if err := curricula.Publish(r, &curriculum); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "published")

	return web.Back()
}
