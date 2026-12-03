package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// The waiting_* columns copy the current step out of the chain, so the Inbox
// finds what waits on a role and scope with an index instead of reading JSON.
func createApprovalTables(ctx context.Context) error {
	err := schema.Create(ctx, "approval_requests", func(table *schema.Blueprint) {
		table.ID()
		table.String("subject_type").Length(60)
		table.BigInteger("subject_id")
		table.String("title")
		table.String("link").Nullable()
		table.JSONB("chain")
		table.Integer("current_step").Default(0)
		table.String("status").Length(20).Default("pending")
		table.String("waiting_role_key").Length(60).Nullable()
		table.String("waiting_scope_type").Length(30).Nullable()
		table.BigInteger("waiting_scope_id").Nullable()
		table.ForeignID("submitted_by_id").References("users").RestrictOnDelete()
		table.Timestamp("submitted_at").Default(db.Raw("current_timestamp"))
		table.Timestamp("decided_at").Nullable()
		table.Timestamps()

		table.Index("waiting_role_key", "waiting_scope_type", "waiting_scope_id")
		table.Index("subject_type", "subject_id")
		table.Check("approval_requests_status_check", "status in ('pending', 'approved', 'returned', 'withdrawn')")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "approval_actions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("approval_request_id").Constrained().RestrictOnDelete()
		table.Integer("step")
		table.String("action").Length(20)
		table.ForeignID("actor_id").References("users").RestrictOnDelete()
		table.ForeignID("role_assignment_id").Nullable().References("role_assignments").RestrictOnDelete()
		table.ForeignID("acting_for_id").Nullable().References("users").RestrictOnDelete()
		table.Text("comment").Nullable()
		table.Timestamp("at").Default(db.Raw("current_timestamp"))

		table.Check("approval_actions_action_check", "action in ('submitted', 'approved', 'returned', 'resubmitted', 'withdrawn')")
	})
}
