package seeders

import (
	"context"

	laravel "go.laravel.com"
)

var All = []laravel.Seeder{
	{Name: "roles", Run: roles},
	{Name: "database", Run: database},
}

// database builds a demo institution for local development. Setup is left
// unfinished, so the system administrator sees the first-run wizard.
func database(ctx context.Context) error {
	return demoInstitution(ctx)
}
