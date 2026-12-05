package admissions

import (
	"context"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
)

// Standing is how a programme's places in an intake are taken up: offers
// accepted, still open to accept, given up, and lapsed ones still holding a
// place until admissions releases them.
type Standing struct {
	ProgrammeID int64   `json:"programme_id" db:"programme_id"`
	Code        string  `json:"code" db:"code"`
	Name        string  `json:"name" db:"name"`
	NameFr      *string `json:"name_fr" db:"name_fr"`
	Places      int     `json:"places" db:"places"`
	Accepted    int     `json:"accepted" db:"accepted"`
	Pending     int     `json:"pending" db:"pending"`
	Declined    int     `json:"declined" db:"declined"`
	Lapsed      int     `json:"lapsed" db:"lapsed"`
	Held        int     `json:"held" db:"held"`
	Waitlist    int     `json:"waitlist" db:"waitlist"`
	Open        int     `json:"open" db:"-"`
}

// StandingsIn is the standing of every programme in the intake the active
// role reaches, by programme code. A declined or released place is open
// again; a lapsed one is held until released.
func StandingsIn(r *web.Request, intakeID int64) ([]Standing, error) {
	where, args, err := reach(r, "programmes p", "p.id = ip.programme_id")
	if err != nil {
		return nil, err
	}

	return standings(r, intakeID, where, args)
}

func standings(ctx context.Context, intakeID int64, where string, args []any) ([]Standing, error) {
	if where == "" {
		where = "true"
	}
	standings, err := db.Select[Standing](ctx, `
		select ip.programme_id, p.code, p.name, p.name_fr, ip.places,
			count(o.id) filter (where o.status = ?) as accepted,
			count(o.id) filter (where o.status = ?) as pending,
			count(o.id) filter (where o.status = ?) as declined,
			count(o.id) filter (where o.status = ?) as lapsed,
			count(o.id) filter (where o.status = ? and o.released_at is null) as held,
			(select count(*) from applications w where w.admission_intake_id = ip.admission_intake_id
				and w.decision_programme_id = ip.programme_id and w.status = ?) as waitlist
		from admission_intake_programmes ip
		join programmes p on p.id = ip.programme_id
		left join offers o on o.programme_id = ip.programme_id
			and o.application_id in (select a.id from applications a where a.admission_intake_id = ip.admission_intake_id)
		where ip.admission_intake_id = ? and `+where+`
		group by ip.programme_id, ip.admission_intake_id, p.code, p.name, p.name_fr, ip.places
		order by p.code`,
		append([]any{models.OfferAccepted, models.OfferPending, models.OfferDeclined, models.OfferLapsed, models.OfferLapsed,
			models.ApplicationWaitlisted, intakeID}, args...)...)
	if err != nil {
		return nil, err
	}
	for i := range standings {
		s := &standings[i]
		s.Open = max(s.Places-s.Accepted-s.Pending-s.Held, 0)
	}

	return standings, nil
}

// ReleaseOffers gives the places held by lapsed offers back to the
// programme. Once released, a place can't come back to the applicant. It
// returns how many were released.
func ReleaseOffers(r *web.Request, ids []int64) (int, error) {
	if len(ids) == 0 {
		return 0, invalid("offers", "Choose at least one lapsed offer.")
	}
	visible, err := VisibleOffers(r)
	if err != nil {
		return 0, err
	}
	released := 0
	err = db.Transaction(r, func(ctx context.Context) error {
		offers, err := model.Query[models.Offer]().Scope(visible).WhereIn("id", ids).OrderBy("id").LockForUpdate().Get(ctx)
		if err != nil {
			return err
		}
		if len(offers) != len(slices.Compact(slices.Sorted(slices.Values(ids)))) {
			return invalid("offers", "Some of these offers aren't yours to release.")
		}
		now, by := date.Now(ctx), models.CurrentUser(r).ID
		for _, offer := range offers {
			if offer.Status != models.OfferLapsed || offer.ReleasedAt != nil {
				return invalid("offers", "Only lapsed offers still holding a place can be released.")
			}
			if err := model.Update(ctx, &offer, db.Values{"released_at": now, "released_by_id": by}); err != nil {
				return err
			}
			if err := audit.Record(r.WithContext(ctx), audit.Entry{
				Action:  "offer.released",
				Subject: &audit.Subject{Type: OfferSubject, ID: offer.ID},
				After:   map[string]any{"programme_id": offer.ProgrammeID},
			}); err != nil {
				return err
			}
			released++
		}

		return nil
	})

	return released, err
}

// IntakesWithOffers is the intakes the active role reaches, newest first,
// with the one asked for (or the newest) picked out, or nil when there are
// none.
func IntakesWithOffers(r *web.Request, id int64) ([]models.AdmissionIntake, *models.AdmissionIntake, error) {
	visible, err := VisibleIntakes(r)
	if err != nil {
		return nil, nil, err
	}
	intakes, err := model.Query[models.AdmissionIntake]().With("academic_year").Scope(visible).
		WhereNe("status", models.IntakeDraft).OrderByDesc("created_at").Get(r)
	if err != nil || len(intakes) == 0 {
		return intakes, nil, err
	}
	if i := slices.IndexFunc(intakes, func(in models.AdmissionIntake) bool { return in.ID == id }); i >= 0 {
		return intakes, &intakes[i], nil
	}

	return intakes, &intakes[0], nil
}
