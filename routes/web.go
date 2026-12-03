package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/language"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Put("/language", language.Update).Name("language.update")

	route.Prefix("/staff").Name("staff.").Group(func(route *routing.Router) {
		route.Inertia("/", "Staff/Home").Name("home")
	})

	route.Prefix("/student").Name("student.").Group(func(route *routing.Router) {
		route.Inertia("/", "Student/Home").Name("home")
	})

	route.Prefix("/apply").Name("apply.").Group(func(route *routing.Router) {
		route.Inertia("/", "Apply/Home").Name("home")
	})

	if cfg.App.Debug {
		route.Inertia("/_ui", "Dev/Components").Name("dev.components")
	}

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
