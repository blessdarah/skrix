package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createCalendarTables(ctx context.Context) error {
	err := schema.Create(ctx, "academic_years", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(20).Unique()
		table.Date("starts_on")
		table.Date("ends_on")
		table.Boolean("is_current").Default(false)
		table.Timestamps()

		table.Check("academic_years_period_check", "ends_on > starts_on")
	})
	if err != nil {
		return err
	}

	// Only one year is current at a time.
	if _, err := db.Unprepared(ctx, "create unique index academic_years_one_current on academic_years (is_current) where is_current"); err != nil {
		return err
	}

	err = schema.Create(ctx, "semesters", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("academic_year_id").Constrained().CascadeOnDelete()
		table.SmallInteger("number")
		table.String("name")
		table.Date("starts_on")
		table.Date("ends_on")
		table.Timestamps()

		table.Unique("academic_year_id", "number")
		table.Check("semesters_period_check", "ends_on > starts_on")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "calendar_windows", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("academic_year_id").Constrained().CascadeOnDelete()
		table.ForeignID("semester_id").Nullable().References("semesters").CascadeOnDelete()
		table.String("kind").Length(30)
		table.String("scope_type").Length(30).Default("university")
		table.BigInteger("scope_id").Nullable()
		table.Timestamp("opens_at")
		table.Timestamp("closes_at")
		table.Timestamps()

		table.Index("kind", "opens_at")
		table.Check("calendar_windows_period_check", "closes_at > opens_at")
		table.Check("calendar_windows_kind_check", "kind in ('admission', 'registration', 'add_drop', 'teaching', 'marks_entry', 'exams', 'publication', 'resits')")
		table.Check("calendar_windows_scope_check", "scope_type in ('university', 'faculty', 'department')")
	})
}
