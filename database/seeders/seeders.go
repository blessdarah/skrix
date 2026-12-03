package seeders

import (
	"context"
	"log/slog"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

var All = []laravel.Seeder{
	{Name: "roles", Run: roles},
	{Name: "grading", Run: gradeScale},
	{Name: "database", Run: database},
}

// database builds a demo institution for local development. Setup is left
// unfinished, so the system administrator sees the first-run wizard. Its
// accounts share a published password, so it never runs on a server.
func database(ctx context.Context) error {
	if env := config.From(ctx).App.Env; env != config.Local && env != config.Testing {
		slog.WarnContext(ctx, "Skipping the demo institution: it only seeds local and testing databases", "env", env)
		return nil
	}

	return demoInstitution(ctx)
}
