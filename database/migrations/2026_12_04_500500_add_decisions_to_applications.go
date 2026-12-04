package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Admissions officers shortlist, waitlist or turn down each application for
// one of its programmes. The decision stays internal, and the application's
// status unchanged, until the Dean approves the admission list.
func addDecisionsToApplications(ctx context.Context) error {
	return schema.Alter(ctx, "applications", func(table *schema.Blueprint) {
		table.String("decision").Length(20).Nullable()
		table.ForeignID("decision_programme_id").Nullable().References("programmes").NullOnDelete()
		table.String("decision_note").Length(300).Nullable()
		table.ForeignID("decided_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamp("decided_at").Nullable()
		table.Index("admission_intake_id", "decision")
	})
}
