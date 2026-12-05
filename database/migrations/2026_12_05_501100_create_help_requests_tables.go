package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// A help request is a question or correction an applicant sends admissions,
// tracked by number. Its messages are the conversation, with staff-only
// notes and the status changes kept in the same thread.
func createHelpRequestsTables(ctx context.Context) error {
	err := schema.Create(ctx, "help_requests", func(table *schema.Blueprint) {
		table.ID()
		table.String("number").Length(20).Nullable().Unique()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.ForeignID("application_id").References("applications").CascadeOnDelete()
		table.String("kind").Length(20)
		table.String("subject").Length(120)
		table.String("field").Length(20).Nullable()
		table.String("current_value").Length(160).Nullable()
		table.String("requested_value").Length(160).Nullable()
		table.String("status").Length(20).Default("new")
		table.ForeignID("assigned_to_id").Nullable().References("users").NullOnDelete()
		table.Date("reply_by")
		table.Date("info_due_on").Nullable()
		table.Timestamp("resolved_at").Nullable()
		table.Timestamps()
		table.Index("status", "reply_by")
		table.Check("help_requests_kind_check", "kind in ('correction', 'payment', 'document', 'other')")
		table.Check("help_requests_field_check", "field is null or field in ('name', 'date_of_birth')")
		table.Check("help_requests_status_check", "status in ('new', 'in_review', 'needs_info', 'replied', 'resolved')")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "help_messages", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("help_request_id").References("help_requests").CascadeOnDelete()
		table.ForeignID("author_id").References("users").RestrictOnDelete()
		table.Boolean("internal").Default(false)
		table.Text("body").Nullable()
		table.ForeignID("stored_file_id").Nullable().References("stored_files").NullOnDelete()
		table.String("event").Length(20).Nullable()
		table.Timestamps()
		table.Index("help_request_id", "created_at")
	})
}
