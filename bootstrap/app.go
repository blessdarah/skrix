package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/access"
	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/support/locale"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Users: []laravel.UserProvider{laravel.Users[models.User](models.Users{})},

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	identity, err := authProps(r)
	if err != nil {
		return nil, err
	}
	institution, err := institutionProps(r)
	if err != nil {
		return nil, err
	}

	props := inertia.Props{
		"name":        config.From(r).App.Name,
		"status":      r.Session().Get("status"),
		"locale":      locale.From(r),
		"locales":     locale.Supported,
		"auth":        identity,
		"institution": institution,
	}
	if r.Is("staff/academics*") && models.CurrentUser(r) != nil {
		if props["academics"], err = academicsPanel(r); err != nil {
			return nil, err
		}
	}
	if r.Is("staff/students*") && models.CurrentUser(r) != nil {
		if props["students"], err = studentsPanel(r); err != nil {
			return nil, err
		}
	}
	if r.Is("staff/money*") && models.CurrentUser(r) != nil {
		if props["money"], err = moneyPanel(r); err != nil {
			return nil, err
		}
	}

	return props, nil
}

func institutionProps(r *web.Request) (map[string]any, error) {
	institution, err := models.CurrentInstitution(r)
	if err != nil {
		return nil, err
	}

	var logo *string
	if institution.LogoPath != nil {
		url, err := storage.Use("public").URL(r, *institution.LogoPath)
		if err != nil {
			return nil, err
		}
		logo = &url
	}

	canSetUp := false
	if models.CurrentUser(r) != nil {
		if canSetUp, err = auth.Can(r, access.CanUniversityWide(r, models.Foundation, models.Enter)); err != nil {
			return nil, err
		}
	}

	return map[string]any{
		"name":          institution.Name,
		"shortName":     institution.ShortName,
		"logoUrl":       logo,
		"modules":       institution.Modules.V,
		"setupComplete": institution.SetupCompletedAt != nil,
		"canSetUp":      canSetUp,
	}, nil
}

type roleSummary struct {
	ID        int64            `json:"id"`
	Key       string           `json:"key"`
	Name      string           `json:"name"`
	ScopeType models.ScopeType `json:"scope_type"`
	ScopeID   *int64           `json:"scope_id"`
	ActingFor *int64           `json:"acting_for_id"`
}

func authProps(r *web.Request) (map[string]any, error) {
	user := models.CurrentUser(r)
	if user == nil {
		return map[string]any{"user": nil, "roles": []roleSummary{}, "activeRoleId": nil}, nil
	}

	assignments, err := access.Assignments(r, user)
	if err != nil {
		return nil, err
	}
	active, err := access.Active(r)
	if err != nil {
		return nil, err
	}

	roles := make([]roleSummary, 0, len(assignments))
	for _, a := range assignments {
		roles = append(roles, roleSummary{ID: a.ID, Key: a.Role.Key, Name: a.Role.Name, ScopeType: a.ScopeType, ScopeID: a.ScopeID, ActingFor: a.ActingForID})
	}

	var activeID *int64
	if active != nil {
		activeID = &active.ID
	}

	return map[string]any{
		"user":         map[string]any{"id": user.ID, "name": user.Name, "email": user.Email, "phone": user.Phone},
		"roles":        roles,
		"activeRoleId": activeID,
	}, nil
}
