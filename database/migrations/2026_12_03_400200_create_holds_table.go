package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createHoldsTable(ctx context.Context) error {
	err := schema.Create(ctx, "holds", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("kind").Length(20)
		table.String("reason")
		table.Text("note").Nullable()
		table.JSONB("blocks")
		table.ForeignID("fee_structure_id").Nullable().Constrained().RestrictOnDelete()
		table.ForeignID("placed_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamp("placed_at").Default(db.Raw("current_timestamp"))
		table.Date("review_on").Nullable()
		table.Timestamp("lifted_at").Nullable()
		table.ForeignID("lifted_by_id").Nullable().References("users").NullOnDelete()
		table.String("lift_reason").Nullable()
		table.Timestamps()

		table.Index("user_id", "lifted_at")
		table.Check("holds_kind_check", "kind in ('financial', 'academic')")
		table.Check("holds_blocks_check", "jsonb_typeof(blocks) = 'array' and jsonb_array_length(blocks) > 0")
	})
	if err != nil {
		return err
	}

	// The nightly sweep and a payment can review the same student at once; a
	// fee structure places at most one active hold on them.
	_, err = db.Exec(ctx, "create unique index holds_active_rule_unique on holds (user_id, fee_structure_id) where lifted_at is null and fee_structure_id is not null")

	return err
}
