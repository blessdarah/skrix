package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRolesTable(ctx context.Context) error {
	return schema.Create(ctx, "roles", func(table *schema.Blueprint) {
		table.ID()
		table.String("key").Length(60).Unique()
		table.String("name")
		table.String("scope_type").Length(30)
		table.JSONB("permissions").Default("{}")
		table.Boolean("session_role").Default(false)
		table.Timestamps()
	})
}
