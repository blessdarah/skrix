package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInstitutionsTable(ctx context.Context) error {
	err := schema.Create(ctx, "institutions", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("short_name").Length(20)
		table.String("logo_path").Nullable()
		table.JSONB("languages").Default(`["en","fr"]`)
		table.String("default_locale").Length(5).Default("en")
		table.String("matricule_format").Length(60).Default("{prefix}{yy}{campus}{seq:4}")
		table.JSONB("modules").Default(`["academics","admissions","students","money","campus","staff","reports"]`)
		table.Timestamp("setup_completed_at").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "campuses", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Length(10).Unique()
		table.String("name")
		table.String("city").Nullable()
		table.Timestamps()
	})
}
