package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// A lapsed offer keeps its place held until admissions releases it, so a
// payment that turns up late can still be matched first.
func addReleasesToOffers(ctx context.Context) error {
	return schema.Alter(ctx, "offers", func(table *schema.Blueprint) {
		table.Timestamp("released_at").Nullable()
		table.ForeignID("released_by_id").Nullable().References("users").NullOnDelete()
	})
}
