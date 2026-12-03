package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProgrammesTables(ctx context.Context) error {
	err := schema.Create(ctx, "programmes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("department_id").Constrained().RestrictOnDelete()
		table.String("code").Length(20).Unique()
		table.String("name")
		table.String("name_fr").Nullable()
		table.String("cycle").Length(20)
		table.SmallInteger("duration_years")
		table.SmallInteger("first_level").Default(100)
		table.Text("entry_requirements").Nullable()
		table.Text("entry_requirements_fr").Nullable()
		table.Timestamps()

		table.Check("programmes_cycle_check", "cycle in ('licence', 'master', 'phd')")
		table.Check("programmes_duration_check", "duration_years between 1 and 8")
		table.Check("programmes_first_level_check", "first_level between 100 and 900 and first_level % 100 = 0")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "programme_options", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("programme_id").Constrained().CascadeOnDelete()
		table.String("code").Length(20)
		table.String("name")
		table.String("name_fr").Nullable()
		table.Timestamps()

		table.Unique("programme_id", "code")
	})
}
