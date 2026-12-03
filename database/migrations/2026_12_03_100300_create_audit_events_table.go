package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// Audit events are evidence, so the database itself refuses to change or
// remove them, whatever code path tries. Foreign keys restrict deletes for the
// same reason: a user or assignment with history is deactivated, never removed.
func createAuditEventsTable(ctx context.Context) error {
	err := schema.Create(ctx, "audit_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("actor_id").Nullable().References("users").RestrictOnDelete()
		table.ForeignID("role_assignment_id").Nullable().References("role_assignments").RestrictOnDelete()
		table.String("role_key").Length(60).Nullable()
		table.String("scope_type").Length(30).Nullable()
		table.BigInteger("scope_id").Nullable()
		table.String("subject_type").Length(60).Nullable()
		table.BigInteger("subject_id").Nullable()
		table.String("action").Length(100)
		table.JSONB("before").Nullable()
		table.JSONB("after").Nullable()
		table.IPAddress("ip").Nullable()
		table.Timestamp("at").Default(db.Raw("current_timestamp"))

		table.Index("subject_type", "subject_id")
		table.Index("actor_id", "at")
		table.Index("action", "at")
	})
	if err != nil {
		return err
	}

	_, err = db.Unprepared(ctx, `
		create function audit_events_append_only() returns trigger language plpgsql as $$
		begin
			raise exception 'audit_events is append-only';
		end;
		$$;

		create trigger audit_events_no_update_or_delete
			before update or delete on audit_events
			for each row execute function audit_events_append_only();
	`)

	return err
}
