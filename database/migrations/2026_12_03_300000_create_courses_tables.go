package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCoursesTables(ctx context.Context) error {
	err := schema.Create(ctx, "courses", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("department_id").Constrained().RestrictOnDelete()
		table.String("code").Length(20).Unique()
		table.String("title")
		table.String("title_fr").Nullable()
		table.SmallInteger("credits")
		table.SmallInteger("lecture_hours").Default(0)
		table.SmallInteger("tutorial_hours").Default(0)
		table.SmallInteger("practical_hours").Default(0)
		table.ForeignID("coordinator_id").Nullable().References("users").NullOnDelete()
		table.Boolean("shared").Default(false)
		table.Timestamps()

		table.Check("courses_credits_check", "credits between 1 and 30")
		table.Check("courses_hours_check", "lecture_hours >= 0 and tutorial_hours >= 0 and practical_hours >= 0")
	})
	if err != nil {
		return err
	}

	// Prerequisites in the same alternative are interchangeable (OR); a student
	// needs one course from every alternative (AND).
	err = schema.Create(ctx, "course_prerequisites", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("course_id").Constrained().CascadeOnDelete()
		table.ForeignID("required_course_id").References("courses").RestrictOnDelete()
		table.SmallInteger("alternative").Default(1)

		table.Unique("course_id", "required_course_id")
		table.Check("course_prerequisites_not_self", "course_id <> required_course_id")
	})
	if err != nil {
		return err
	}

	// An equivalence is stored once, lower id first, and reads both ways.
	return schema.Create(ctx, "course_equivalences", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("course_id").Constrained().CascadeOnDelete()
		table.ForeignID("equivalent_id").References("courses").CascadeOnDelete()

		table.Unique("course_id", "equivalent_id")
		table.Check("course_equivalences_ordered", "course_id < equivalent_id")
	})
}
