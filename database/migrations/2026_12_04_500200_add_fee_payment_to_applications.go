package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addFeePaymentToApplications(ctx context.Context) error {
	return schema.Alter(ctx, "applications", func(table *schema.Blueprint) {
		table.ForeignID("fee_payment_id").Nullable().References("payments").RestrictOnDelete()
	})
}
