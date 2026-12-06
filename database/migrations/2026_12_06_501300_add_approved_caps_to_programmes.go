package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// An intake can't offer more places on a programme than the cap its Dean
// approved. Admissions asks the Dean to raise a cap through the approval
// engine, and the cap only changes once the Dean approves.
func addApprovedCapsToProgrammes(ctx context.Context) error {
	err := schema.Alter(ctx, "programmes", func(table *schema.Blueprint) {
		table.Integer("approved_cap").Nullable()
		table.Check("programmes_approved_cap_check", "approved_cap is null or approved_cap between 1 and 5000")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "programme_cap_requests", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("programme_id").References("programmes").CascadeOnDelete()
		table.ForeignID("admission_intake_id").Nullable().References("admission_intakes").NullOnDelete()
		table.Integer("current_cap").Nullable()
		table.Integer("requested_cap")
		table.Text("reason").Nullable()
		table.String("status").Length(20).Default("pending")
		table.ForeignID("requested_by_id").References("users").RestrictOnDelete()
		table.ForeignID("approval_request_id").Nullable().References("approval_requests").NullOnDelete()
		table.Timestamp("decided_at").Nullable()
		table.Timestamps()
		table.Index("programme_id", "status")
		table.Check("programme_cap_requests_status_check", "status in ('pending', 'returned', 'approved')")
		table.Check("programme_cap_requests_cap_check", "requested_cap between 1 and 5000")
	})
	if err != nil {
		return err
	}

	// A programme waits on one request at a time.
	_, err = db.Exec(ctx, "create unique index programme_cap_requests_one_pending on programme_cap_requests (programme_id) where status = 'pending'")

	return err
}
