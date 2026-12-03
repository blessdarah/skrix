package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGradingTables(ctx context.Context) error {
	err := schema.Create(ctx, "academic_rules", func(table *schema.Blueprint) {
		table.ID()
		table.SmallInteger("ca_weight").Default(30)
		table.SmallInteger("exam_weight").Default(70)
		table.SmallInteger("pass_mark").Default(50)
		table.Boolean("compensation_enabled").Default(true)
		table.SmallInteger("compensation_min_mark").Default(35)
		table.Decimal("compensation_min_gpa", 3, 2).Default("2.00")
		table.Decimal("probation_cgpa", 3, 2).Default("1.50")
		table.String("resit_cap_letter").Length(4).Default("C")
		table.SmallInteger("attendance_threshold").Default(75)
		table.SmallInteger("min_credits").Default(18)
		table.SmallInteger("max_credits").Default(36)
		table.Timestamps()

		table.Check("academic_rules_weights_check", "ca_weight >= 0 and exam_weight >= 0 and ca_weight + exam_weight = 100")
		table.Check("academic_rules_marks_check", "pass_mark between 0 and 100 and compensation_min_mark between 0 and pass_mark")
		table.Check("academic_rules_attendance_check", "attendance_threshold between 0 and 100")
		table.Check("academic_rules_credits_check", "min_credits >= 0 and min_credits <= max_credits")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "grade_bands", func(table *schema.Blueprint) {
		table.ID()
		table.String("letter").Length(4).Unique()
		table.SmallInteger("min_mark")
		table.SmallInteger("max_mark")
		table.Decimal("points", 3, 2)
		table.Boolean("passing")
		table.Timestamps()

		table.Check("grade_bands_marks_check", "min_mark between 0 and 100 and max_mark between min_mark and 100")
	})
}
