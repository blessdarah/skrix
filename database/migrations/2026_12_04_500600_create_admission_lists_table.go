package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// An admission list is one faculty's decisions in an intake, sent to its
// Dean. Each decided application points at the list it went out on, so the
// decisions freeze while the Dean holds the list and publish when it's
// approved.
func createAdmissionListsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "admission_lists", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("admission_intake_id").References("admission_intakes").CascadeOnDelete()
		table.ForeignID("faculty_id").References("faculties").RestrictOnDelete()
		table.String("code").Length(40)
		table.SmallInteger("version").Default(1)
		table.String("status").Length(20)
		table.ForeignID("approval_request_id").Nullable().References("approval_requests").NullOnDelete()
		table.ForeignID("sent_by_id").References("users").RestrictOnDelete()
		table.Timestamp("sent_at")
		table.Timestamp("approved_at").Nullable()
		table.Timestamps()
		table.Unique("admission_intake_id", "faculty_id")
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "applications", func(table *schema.Blueprint) {
		table.ForeignID("admission_list_id").Nullable().References("admission_lists").NullOnDelete()
	})
}
