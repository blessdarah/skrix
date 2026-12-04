package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAdmissionIntakesTables(ctx context.Context) error {
	err := schema.Create(ctx, "admission_intakes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("academic_year_id").Constrained().RestrictOnDelete()
		table.String("code").Length(30).Unique()
		table.String("name").Length(80)
		table.String("name_fr").Length(80).Nullable()
		table.String("status").Length(20).Default("draft")
		table.Date("opens_on").Nullable()
		table.Date("closes_on").Nullable()
		table.Date("list_due_on").Nullable()
		table.Date("letters_by").Nullable()
		table.Date("accept_by").Nullable()
		table.SmallInteger("max_choices").Default(3)
		table.BigInteger("form_fee").Default(0)
		table.BigInteger("acceptance_fee").Default(0)
		table.JSONB("documents").Default(`[]`)
		table.ForeignID("created_by_id").References("users").RestrictOnDelete()
		table.ForeignID("opened_by_id").Nullable().References("users").RestrictOnDelete()
		table.Timestamp("opened_at").Nullable()
		table.Timestamp("closed_at").Nullable()
		table.Timestamps()

		table.Check("admission_intakes_status_check", "status in ('draft', 'open', 'closed', 'archived')")
		table.Check("admission_intakes_fees_check", "form_fee >= 0 and acceptance_fee >= 0")
		table.Check("admission_intakes_choices_check", "max_choices between 1 and 5")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "admission_intake_programmes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("admission_intake_id").Constrained().CascadeOnDelete()
		table.ForeignID("programme_id").Constrained().RestrictOnDelete()
		table.Integer("places")
		table.String("route").Length(20).Default("on_file")
		table.Date("exam_on").Nullable()
		table.Timestamps()

		table.Unique("admission_intake_id", "programme_id")
		table.Check("admission_intake_programmes_places_check", "places > 0")
		table.Check("admission_intake_programmes_route_check", "route in ('on_file', 'concours', 'on_file_interview')")
	})
}
