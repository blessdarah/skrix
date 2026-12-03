package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLedgerTables(ctx context.Context) error {
	err := schema.Create(ctx, "invoices", func(table *schema.Blueprint) {
		table.ID()
		table.String("number").Length(30).Unique()
		table.ForeignID("user_id").Constrained().RestrictOnDelete()
		table.ForeignID("academic_year_id").Constrained().RestrictOnDelete()
		table.ForeignID("fee_structure_id").Nullable().Constrained().RestrictOnDelete()
		table.ForeignID("programme_id").Nullable().Constrained().RestrictOnDelete()
		table.SmallInteger("level").Nullable()
		table.String("category").Length(20)
		table.String("status").Length(20).Default("open")
		table.Date("issued_on")
		table.ForeignID("issued_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		// A student is invoiced once per structure; a second invoice would bill
		// the same year twice.
		table.Unique("user_id", "fee_structure_id")
		table.Index("user_id", "academic_year_id")
		table.Check("invoices_category_check", "category in ('national', 'cemac', 'international')")
		table.Check("invoices_status_check", "status in ('open', 'void')")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "invoice_lines", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("invoice_id").Constrained().CascadeOnDelete()
		table.String("label")
		table.String("note").Nullable()
		table.String("kind").Length(20).Default("charge")
		table.BigInteger("amount")
		table.Date("due_on")
		table.SmallInteger("position")

		table.Check("invoice_lines_kind_check", "kind in ('charge', 'discount', 'penalty')")
		table.Check("invoice_lines_amount_check", "(kind = 'discount' and amount <= 0) or (kind <> 'discount' and amount >= 0)")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "payments", func(table *schema.Blueprint) {
		table.ID()
		table.String("number").Length(30).Unique()
		table.ForeignID("user_id").Constrained().RestrictOnDelete()
		table.BigInteger("amount")
		table.String("channel").Length(30)
		table.String("reference").Length(100).Nullable()
		table.String("status").Length(20).Default("pending")
		table.Timestamp("paid_at").Nullable()
		table.ForeignID("recorded_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		// Providers retry webhooks; the same reference must never post twice.
		table.Unique("channel", "reference")
		table.Index("user_id", "status")
		table.Check("payments_amount_check", "amount > 0")
		table.Check("payments_channel_check", "channel in ('mtn_momo', 'orange_money', 'bank', 'cash')")
		table.Check("payments_status_check", "status in ('pending', 'succeeded', 'failed', 'expired')")
	})
	if err != nil {
		return err
	}

	// The ledger is append-only: a mistake is corrected with an adjustment,
	// never by changing or deleting an entry.
	return schema.Create(ctx, "ledger_entries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().RestrictOnDelete()
		table.String("kind").Length(20)
		table.BigInteger("amount")
		table.ForeignID("invoice_id").Nullable().Constrained().RestrictOnDelete()
		table.ForeignID("invoice_line_id").Nullable().Constrained().RestrictOnDelete()
		table.ForeignID("payment_id").Nullable().Constrained().RestrictOnDelete()
		table.String("memo").Nullable()
		table.ForeignID("created_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamp("posted_at")

		table.Index("user_id", "posted_at")
		table.Unique("payment_id", "kind")
		table.Check("ledger_entries_kind_check", "kind in ('charge', 'payment', 'adjustment', 'refund')")
	})
}
