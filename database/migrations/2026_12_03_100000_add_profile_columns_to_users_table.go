package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addProfileColumnsToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("phone").Length(20).Nullable().Unique()
		table.String("locale").Length(5).Default("en")
		table.String("photo_path").Nullable()
		table.String("status").Length(20).Default("active")
		table.Text("two_factor_secret").Nullable()
		table.Text("two_factor_recovery_codes").Nullable()
		table.Timestamp("two_factor_confirmed_at").Nullable()

		table.Check("users_status_check", "status in ('invited', 'active', 'deactivated')")
	})
}
