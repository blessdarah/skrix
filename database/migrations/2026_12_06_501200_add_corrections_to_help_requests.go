package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// A correction changes the applicant's record only once a second officer
// approves it, so a request remembers who checked the documents, the note
// written to the record, and the approval request it waits on.
func addCorrectionsToHelpRequests(ctx context.Context) error {
	err := schema.Alter(ctx, "help_requests", func(table *schema.Blueprint) {
		table.ForeignID("checked_by_id").Nullable().References("users").NullOnDelete()
		table.Text("record_note").Nullable()
		table.ForeignID("approval_request_id").Nullable().References("approval_requests").NullOnDelete()
		table.Timestamp("corrected_at").Nullable()
	})
	if err != nil {
		return err
	}
	if _, err := db.Exec(ctx, "alter table help_requests drop constraint help_requests_status_check"); err != nil {
		return err
	}
	_, err = db.Exec(ctx, "alter table help_requests add constraint help_requests_status_check check (status in ('new', 'in_review', 'needs_info', 'replied', 'awaiting_approval', 'resolved'))")

	return err
}
