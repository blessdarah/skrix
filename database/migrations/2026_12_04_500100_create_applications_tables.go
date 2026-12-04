package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createApplicationsTables(ctx context.Context) error {
	err := schema.Create(ctx, "applications", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("admission_intake_id").Constrained().RestrictOnDelete()
		table.ForeignID("user_id").Constrained().RestrictOnDelete()
		table.String("number").Length(20).Nullable().Unique()
		table.String("status").Length(20).Default("draft")
		table.Date("date_of_birth").Nullable()
		table.String("sex").Length(10).Nullable()
		table.String("nationality").Length(60).Nullable()
		table.String("region_of_origin").Length(30).Nullable()
		table.String("town_of_origin").Length(80).Nullable()
		table.String("id_type").Length(20).Nullable()
		table.String("id_last4").Length(4).Nullable()
		table.String("address").Length(160).Nullable()
		table.String("emergency_name").Length(120).Nullable()
		table.String("emergency_relationship").Length(20).Nullable()
		table.String("emergency_phone").Length(20).Nullable()
		table.JSONB("exam").Nullable()
		table.Timestamp("submitted_at").Nullable()
		table.Timestamp("withdrawn_at").Nullable()
		table.Timestamps()

		table.Unique("admission_intake_id", "user_id")
		table.Check("applications_status_check", "status in ('draft', 'submitted', 'in_vetting', 'needs_info', 'shortlisted', 'waitlisted', 'admitted', 'not_admitted', 'withdrawn')")
		table.Check("applications_sex_check", "sex in ('female', 'male')")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "application_choices", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("application_id").Constrained().CascadeOnDelete()
		table.SmallInteger("rank")
		table.ForeignID("programme_id").Constrained().RestrictOnDelete()
		table.Timestamps()

		table.Unique("application_id", "rank")
		table.Unique("application_id", "programme_id")
		table.Check("application_choices_rank_check", "rank between 1 and 5")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "application_documents", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("application_id").Constrained().CascadeOnDelete()
		table.String("key").Length(60)
		table.ForeignID("stored_file_id").Constrained().RestrictOnDelete()
		table.String("status").Length(20).Default("uploaded")
		table.Timestamps()

		table.Unique("application_id", "key")
		table.Check("application_documents_status_check", "status in ('uploaded', 'verified', 'rejected')")
	})
}
