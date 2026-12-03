package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createRoleAssignmentsTable(ctx context.Context) error {
	return schema.Create(ctx, "role_assignments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("role_id").Constrained().RestrictOnDelete()
		table.String("scope_type").Length(30)
		table.BigInteger("scope_id").Nullable()
		table.Timestamp("starts_at").Default(db.Raw("current_timestamp"))
		table.Timestamp("ends_at").Nullable()
		table.Timestamp("expired_at").Nullable()
		table.ForeignID("acting_for_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Index("user_id", "expired_at")
		table.Index("scope_type", "scope_id")
		table.Check("role_assignments_period_check", "ends_at is null or ends_at > starts_at")
	})
}
