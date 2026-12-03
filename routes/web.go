package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/academicyears"
	"app/handlers/activerole"
	"app/handlers/appointments"
	"app/handlers/campuses"
	"app/handlers/departments"
	"app/handlers/faculties"
	"app/handlers/files"
	"app/handlers/home"
	"app/handlers/inbox"
	"app/handlers/inboxapprovals"
	"app/handlers/inboxreturns"
	"app/handlers/institution"
	"app/handlers/institutionlogo"
	"app/handlers/language"
	"app/handlers/semesters"
	"app/handlers/sessions"
	"app/handlers/welcome"
	"app/handlers/windows"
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
		route.Get("/files/{file}", files.Show).Name("files.show")

		route.Prefix("/staff").Name("staff.").Group(func(route *routing.Router) {
			route.Inertia("/", "Staff/Home").Name("home")

			route.Get("/inbox", inbox.Index).Name("inbox")
			route.Post("/inbox/{request}/approval", inboxapprovals.Store).Name("inbox.approval")
			route.Post("/inbox/{request}/return", inboxreturns.Store).Name("inbox.return")

			route.Get("/setup", institution.Edit).Name("setup")
			route.Put("/setup", institution.Update).Name("setup.update")
			route.Post("/setup/logo", institutionlogo.Store).Name("setup.logo")
			route.Post("/setup/campuses", campuses.Store).Name("campuses.store")
			route.Put("/setup/campuses/{campus}", campuses.Update).Name("campuses.update")

			route.Prefix("/academics").Name("academics.").Group(func(route *routing.Router) {
				route.Get("/structure", faculties.Index).Name("structure")
				route.Post("/faculties", faculties.Store).Name("faculties.store")
				route.Put("/faculties/{faculty}", faculties.Update).Name("faculties.update")
				route.Post("/departments", departments.Store).Name("departments.store")
				route.Put("/departments/{department}", departments.Update).Name("departments.update")
				route.Post("/appointments", appointments.Store).Name("appointments.store")

				route.Get("/calendar", academicyears.Index).Name("calendar")
				route.Post("/years", academicyears.Store).Name("years.store")
				route.Put("/years/{year}", academicyears.Update).Name("years.update")
				route.Post("/years/{year}/semesters", semesters.Store).Name("semesters.store")
				route.Put("/semesters/{semester}", semesters.Update).Name("semesters.update")
				route.Post("/years/{year}/windows", windows.Store).Name("windows.store")
				route.Put("/windows/{window}", windows.Update).Name("windows.update")
			})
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
