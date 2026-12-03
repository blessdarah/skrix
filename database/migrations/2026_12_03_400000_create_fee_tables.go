package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFeeTables(ctx context.Context) error {
	err := schema.Create(ctx, "fee_structures", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("academic_year_id").Constrained().RestrictOnDelete()
		table.ForeignID("faculty_id").Nullable().Constrained().RestrictOnDelete()
		table.String("code").Length(20)
		table.String("name")
		table.String("status").Length(20).Default("draft")
		table.BigInteger("penalty_amount").Default(0)
		table.String("penalty_kind").Length(20).Default("flat")
		table.SmallInteger("penalty_after_days").Default(15)
		table.String("penalty_per").Length(20).Default("instalment")
		table.SmallInteger("hold_grace_days").Default(15)
		table.BigInteger("hold_min_balance").Default(5000)
		table.JSONB("hold_blocks").Default(`["registration", "results", "transcripts"]`)
		table.Date("invoices_on").Nullable()
		table.ForeignID("copied_from_id").Nullable().References("fee_structures").NullOnDelete()
		table.ForeignID("approval_request_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("created_by_id").References("users").RestrictOnDelete()
		table.Timestamps()

		table.Unique("academic_year_id", "code")
		table.Check("fee_structures_status_check", "status in ('draft', 'submitted', 'returned', 'approved')")
		table.Check("fee_structures_penalty_check", "penalty_amount >= 0 and penalty_kind in ('flat', 'percent') and penalty_per in ('instalment', 'invoice')")
		table.Check("fee_structures_hold_check", "hold_grace_days >= 0 and hold_min_balance >= 0")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "fee_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("fee_structure_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("note").Nullable()
		table.BigInteger("amount_national")
		table.BigInteger("amount_cemac")
		table.BigInteger("amount_international")
		table.Boolean("optional").Default(false)
		table.JSONB("only_programme_ids").Default("[]")
		table.SmallInteger("position")

		table.Check("fee_items_amounts_check", "amount_national >= 0 and amount_cemac >= 0 and amount_international >= 0")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "fee_instalments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("fee_structure_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.SmallInteger("share")
		table.Date("due_on")
		table.SmallInteger("position")

		table.Check("fee_instalments_share_check", "share between 1 and 100")
	})
	if err != nil {
		return err
	}

	// Which programme levels a structure prices. Drafts may overlap while the
	// Bursar works; Problems refuses to submit one that does.
	return schema.Create(ctx, "fee_coverages", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("fee_structure_id").Constrained().CascadeOnDelete()
		table.ForeignID("programme_id").Constrained().RestrictOnDelete()
		table.SmallInteger("level")

		table.Unique("fee_structure_id", "programme_id", "level")
		table.Index("programme_id", "level")
	})
}
