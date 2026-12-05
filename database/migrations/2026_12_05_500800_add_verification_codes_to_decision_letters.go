package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// Each decision letter carries a code that banks, embassies and
// scholarship bodies enter on the public verify page to confirm it is
// genuine. Letters sent before codes existed get one here.
func addVerificationCodesToDecisionLetters(ctx context.Context) error {
	err := schema.Alter(ctx, "decision_letters", func(table *schema.Blueprint) {
		table.String("verification_code").Length(20).Nullable().Unique()
	})
	if err != nil {
		return err
	}
	if _, err := db.Exec(ctx, "update decision_letters set verification_code = coalesce(nullif(left(upper(regexp_replace((select short_name from institutions order by id limit 1), '[^A-Za-z0-9]', '', 'g')), 4), ''), 'DL') || '-' || upper(substr(md5(random()::text || id::text), 1, 4)) || '-' || upper(substr(md5(random()::text || id::text), 1, 4)) where verification_code is null"); err != nil {
		return err
	}
	_, err = db.Exec(ctx, "alter table decision_letters alter column verification_code set not null")

	return err
}
