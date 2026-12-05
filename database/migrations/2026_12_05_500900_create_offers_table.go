package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// An offer is a place an admitted applicant can take until it expires: they
// accept it by paying the acceptance fee, or decline it, and an offer left
// unpaid lapses. Applications admitted before offers existed get theirs here.
func createOffersTable(ctx context.Context) error {
	err := schema.Create(ctx, "offers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("application_id").Unique().References("applications").CascadeOnDelete()
		table.ForeignID("programme_id").References("programmes").RestrictOnDelete()
		table.String("kind").Length(20)
		table.String("status").Length(20).Default("pending")
		table.Timestamp("expires_at")
		table.ForeignID("payment_id").Nullable().References("payments").NullOnDelete()
		table.Timestamp("accepted_at").Nullable()
		table.Timestamp("declined_at").Nullable()
		table.String("decline_reason").Length(300).Nullable()
		table.Timestamp("lapsed_at").Nullable()
		table.Timestamps()
		table.Index("status", "expires_at")
		table.Check("offers_status_check", "status in ('pending', 'accepted', 'declined', 'lapsed')")
		table.Check("offers_kind_check", "kind in ('place', 'waitlist')")
	})
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `insert into offers (application_id, programme_id, kind, status, expires_at, created_at, updated_at)
		select a.id, a.decision_programme_id, 'place', 'pending',
			coalesce(i.accept_by + interval '1 day' - interval '1 second', l.approved_at + interval '14 days'), now(), now()
		from applications a
		join admission_lists l on l.id = a.admission_list_id
		join admission_intakes i on i.id = a.admission_intake_id
		where a.status = 'admitted' and a.decision_programme_id is not null and l.approved_at is not null`)

	return err
}
