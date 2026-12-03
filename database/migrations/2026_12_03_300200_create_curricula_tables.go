package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createCurriculaTables(ctx context.Context) error {
	err := schema.Create(ctx, "curricula", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("programme_id").Constrained().RestrictOnDelete()
		table.ForeignID("programme_option_id").Nullable().Constrained().RestrictOnDelete()
		table.SmallInteger("intake_year")
		table.String("status").Length(20).Default("draft")
		table.ForeignID("approval_request_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("created_by_id").References("users").RestrictOnDelete()
		table.ForeignID("published_by_id").Nullable().References("users").RestrictOnDelete()
		table.Timestamp("published_at").Nullable()
		table.Timestamps()

		table.Check("curricula_status_check", "status in ('draft', 'submitted', 'returned', 'approved', 'published')")
		table.Check("curricula_intake_check", "intake_year between 2000 and 2100")
	})
	if err != nil {
		return err
	}

	// One curriculum per programme, option and intake; a programme without an
	// option counts as one option of its own.
	_, err = db.Unprepared(ctx, `create unique index curricula_one_per_intake
		on curricula (programme_id, coalesce(programme_option_id, 0), intake_year)`)
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "curriculum_courses", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("curriculum_id").References("curricula").CascadeOnDelete()
		table.ForeignID("course_id").Constrained().RestrictOnDelete()
		table.SmallInteger("level")
		table.SmallInteger("semester")
		table.String("kind").Length(20).Default("core")

		table.Unique("curriculum_id", "course_id")
		table.Check("curriculum_courses_kind_check", "kind in ('core', 'elective')")
		table.Check("curriculum_courses_semester_check", "semester between 1 and 3")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "curriculum_terms", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("curriculum_id").References("curricula").CascadeOnDelete()
		table.SmallInteger("level")
		table.SmallInteger("semester")
		table.SmallInteger("min_credits")
		table.SmallInteger("max_credits")

		table.Unique("curriculum_id", "level", "semester")
		table.Check("curriculum_terms_credits_check", "min_credits >= 0 and min_credits <= max_credits")
	})
}
