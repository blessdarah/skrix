package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// An applicant who withdraws may apply to the same intake again, so only
// one application per intake that isn't withdrawn is unique.
func allowReapplyingAfterWithdrawal(ctx context.Context) error {
	err := schema.Alter(ctx, "applications", func(table *schema.Blueprint) {
		table.String("withdraw_reason").Length(200).Nullable()
	})
	if err != nil {
		return err
	}
	if _, err := db.Exec(ctx, "alter table applications drop constraint applications_admission_intake_id_user_id_unique"); err != nil {
		return err
	}
	_, err = db.Exec(ctx, "create unique index applications_active_unique on applications (admission_intake_id, user_id) where status <> 'withdrawn'")

	return err
}
