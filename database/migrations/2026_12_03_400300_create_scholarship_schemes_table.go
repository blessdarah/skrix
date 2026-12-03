package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createScholarshipSchemesTable(ctx context.Context) error {
	return schema.Create(ctx, "scholarship_schemes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("academic_year_id").Constrained().RestrictOnDelete()
		table.String("code").Length(20)
		table.String("name")
		table.String("kind").Length(20)
		table.BigInteger("value")
		table.JSONB("covers").Default(`[]`)
		table.Boolean("covers_penalties").Default(false)
		table.JSONB("rules").Default(`[]`)
		table.String("renewal").Length(20).Default("none")
		table.BigInteger("budget_cap")
		table.String("sponsor").Nullable()
		table.String("status").Length(20).Default("draft")
		table.ForeignID("approval_request_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("created_by_id").References("users").RestrictOnDelete()
		table.Timestamps()

		table.Unique("academic_year_id", "code")
		table.Check("scholarship_schemes_kind_check", "kind in ('percentage', 'fixed', 'full')")
		table.Check("scholarship_schemes_value_check",
			"(kind = 'percentage' and value between 1 and 100) or (kind = 'fixed' and value > 0) or (kind = 'full' and value = 100)")
		table.Check("scholarship_schemes_renewal_check", "renewal in ('none', 'yearly', 'while_eligible')")
		table.Check("scholarship_schemes_status_check", "status in ('draft', 'submitted', 'returned', 'approved')")
		table.Check("scholarship_schemes_budget_check", "budget_cap >= 0")
	})
}
