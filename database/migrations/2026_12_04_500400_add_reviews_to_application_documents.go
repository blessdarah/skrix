package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Admissions staff verify each document or ask for a clearer copy by a
// date. A replacement keeps the file it replaced, so both can be compared.
func addReviewsToApplicationDocuments(ctx context.Context) error {
	return schema.Alter(ctx, "application_documents", func(table *schema.Blueprint) {
		table.String("note").Length(300).Nullable()
		table.Date("due_on").Nullable()
		table.ForeignID("reviewed_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamp("reviewed_at").Nullable()
		table.ForeignID("previous_stored_file_id").Nullable().References("stored_files").NullOnDelete()
	})
}
