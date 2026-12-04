package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBankSlipsTable(ctx context.Context) error {
	err := schema.Alter(ctx, "payments", func(table *schema.Blueprint) {
		table.String("phone").Length(20).Nullable()
		table.String("purpose").Nullable()
		table.String("failure_reason").Nullable()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "bank_slips", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().RestrictOnDelete()
		table.ForeignID("payment_id").Unique().Constrained().RestrictOnDelete()
		table.ForeignID("stored_file_id").Constrained().RestrictOnDelete()
		table.String("bank").Length(80)
		table.String("slip_number").Length(40)
		table.Date("paid_on")
		table.String("status").Length(20).Default("pending")
		table.ForeignID("reviewed_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamp("reviewed_at").Nullable()
		table.String("reject_reason").Nullable()
		table.Timestamps()

		table.Index("status", "created_at")
		table.Check("bank_slips_status_check", "status in ('pending', 'confirmed', 'rejected', 'withdrawn')")
	})
}
