package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFacultiesAndDepartmentsTables(ctx context.Context) error {
	err := schema.Create(ctx, "faculties", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("campus_id").Nullable().References("campuses").RestrictOnDelete()
		table.String("kind").Length(20).Default("faculty")
		table.String("code").Length(20).Unique()
		table.String("name")
		table.String("name_fr").Nullable()
		table.String("affiliated_with").Nullable()
		table.Timestamps()

		table.Check("faculties_kind_check", "kind in ('faculty', 'school', 'institute')")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "departments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("faculty_id").Constrained().RestrictOnDelete()
		table.String("code").Length(20).Unique()
		table.String("name")
		table.String("name_fr").Nullable()
		table.Timestamps()
	})
}
