package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createScholarshipAwardsTables(ctx context.Context) error {
	err := schema.Create(ctx, "scholarship_nominations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("scholarship_scheme_id").Constrained().CascadeOnDelete()
		table.ForeignID("nominated_by_id").References("users").RestrictOnDelete()
		table.Text("note").Nullable()
		table.String("status").Length(20).Default("pending")
		table.ForeignID("decided_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamp("decided_at").Nullable()
		table.Text("decision_comment").Nullable()
		table.Timestamps()

		table.Index("scholarship_scheme_id", "status")
		table.Check("scholarship_nominations_status_check", "status in ('pending', 'decided')")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "scholarship_awards", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("scholarship_scheme_id").Constrained().RestrictOnDelete()
		table.ForeignID("scholarship_nomination_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("user_id").Constrained().RestrictOnDelete()
		table.ForeignID("invoice_id").Constrained().RestrictOnDelete()
		table.BigInteger("amount")
		table.String("status").Length(20).Default("nominated")
		table.ForeignID("approved_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamp("approved_at").Nullable()
		table.ForeignID("revoked_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamp("revoked_at").Nullable()
		table.String("revoke_reason").Nullable()
		table.Timestamps()

		table.Index("user_id")
		table.Check("scholarship_awards_status_check", "status in ('nominated', 'approved', 'returned', 'revoked')")
		table.Check("scholarship_awards_amount_check", "amount >= 0")
	})
	if err != nil {
		return err
	}

	// A student holds a scheme once: nominating again waits until the last
	// award is returned or revoked.
	if _, err := db.Exec(ctx, "create unique index scholarship_awards_live_unique on scholarship_awards (scholarship_scheme_id, user_id) where status in ('nominated', 'approved')"); err != nil {
		return err
	}

	return schema.Alter(ctx, "invoice_lines", func(table *schema.Blueprint) {
		table.ForeignID("scholarship_award_id").Nullable().Constrained().RestrictOnDelete()
	})
}
