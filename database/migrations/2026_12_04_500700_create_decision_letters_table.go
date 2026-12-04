package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// A decision letter records what each applicant was told, in which
// language and over which channels, once the Dean approved their faculty's
// admission list. An application gets one letter.
func createDecisionLettersTable(ctx context.Context) error {
	return schema.Create(ctx, "decision_letters", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("application_id").Unique().References("applications").CascadeOnDelete()
		table.ForeignID("admission_list_id").References("admission_lists").CascadeOnDelete()
		table.String("kind").Length(20)
		table.String("locale").Length(5)
		table.String("reference").Length(40).Unique()
		table.Boolean("emailed").Default(false)
		table.Boolean("texted").Default(false)
		table.ForeignID("sent_by_id").References("users").RestrictOnDelete()
		table.Timestamp("sent_at")
		table.Timestamps()
	})
}
