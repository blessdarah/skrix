package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/activerole"
	"app/handlers/home"
	"app/handlers/language"
	"app/handlers/sessions"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Put("/language", language.Update).Name("language.update")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).Name("login.store")
	})

	route.Prefix("/apply").Name("apply.").Group(func(route *routing.Router) {
		route.Inertia("/", "Apply/Home").Name("home")
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/home", home.Show).Name("home")
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Put("/active-role", activerole.Update).Name("active-role.update")

		route.Prefix("/staff").Name("staff.").Group(func(route *routing.Router) {
			route.Inertia("/", "Staff/Home").Name("home")
		})

		route.Prefix("/student").Name("student.").Group(func(route *routing.Router) {
			route.Inertia("/", "Student/Home").Name("home")
		})
	})

	if cfg.App.Debug {
		route.Inertia("/_ui", "Dev/Components").Name("dev.components")
	}

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
