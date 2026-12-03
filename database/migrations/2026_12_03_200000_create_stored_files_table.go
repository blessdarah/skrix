package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createStoredFilesTable(ctx context.Context) error {
	return schema.Create(ctx, "stored_files", func(table *schema.Blueprint) {
		table.ID()
		table.String("disk").Length(30)
		table.String("path").Unique()
		table.String("original_name")
		table.String("mime_type").Length(100)
		table.BigInteger("size")
		table.ForeignID("uploaded_by_id").Nullable().References("users").RestrictOnDelete()
		table.Timestamps()
	})
}
