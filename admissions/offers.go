package admissions

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/audit"
	"app/ledger"
	"app/models"
	"app/payments"
)

// OfferSubject is how the audit log names an offer.
const OfferSubject = "offer"

// fallbackAcceptance is how long an offer stays open when its intake has no
// accept-by date.
const fallbackAcceptance = 14 * 24 * time.Hour

// OfferExpiry is when an offer made at the given time stops: the last second
// of the intake's accept-by day, in the university's time zone.
func OfferExpiry(intake models.AdmissionIntake, made time.Time) time.Time {
	if intake.AcceptBy == nil {
		return made.Add(fallbackAcceptance)
	}

	return intake.AcceptBy.AddDays(1).In(made.Location()).Add(-time.Second)
}

// makeOffers gives every application admitted on a list its place to take.
func makeOffers(ctx context.Context, intake models.AdmissionIntake, applications []models.Application) error {
	now := date.Now(ctx)
	for _, application := range applications {
		if application.Status != models.ApplicationAdmitted || application.DecisionProgrammeID == nil {
			continue
		}
		offer := models.Offer{
			ApplicationID: application.ID, ProgrammeID: *application.DecisionProgrammeID,
			Kind: models.OfferPlace, ExpiresAt: OfferExpiry(intake, now),
		}
		if err := model.Create(ctx, &offer); err != nil {
			return err
		}
	}

	return nil
}

// OfferOf is the application's offer with its latest payment, or nil when
// it has none.
func OfferOf(ctx context.Context, applicationID int64) (*models.Offer, error) {
	offer, err := model.Query[models.Offer]().With("payment").WhereEq("application_id", applicationID).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}

	return &offer, err
}

// Waiting reports whether the offer's payment prompt is still on the phone.
func Waiting(offer models.Offer) bool {
	return offer.Payment != nil && offer.Payment.Status == models.PaymentPending
}

// openOffer locks the application's offer and refuses one that can no
// longer be acted on.
func openOffer(ctx context.Context, applicationID int64) (models.Offer, error) {
	offer, err := model.Query[models.Offer]().With("payment").WhereEq("application_id", applicationID).LockForUpdate().First(ctx)
	if db.IsNotFound(err) {
		return offer, auth.DenyAsNotFound()
	}
	if err != nil {
		return offer, err
	}
	application, err := model.Find[models.Application](ctx, offer.ApplicationID)
	if err != nil {
		return offer, err
	}
	switch {
	case application.Status != models.ApplicationAdmitted && application.Status != models.ApplicationWaitlisted:
		return offer, auth.Deny("This application is no longer open, so its offer can't be taken up.")
	case offer.Status == models.OfferAccepted:
		return offer, auth.Deny("You have already accepted this offer.")
	case offer.Status == models.OfferDeclined:
		return offer, auth.Deny("You declined this offer, so it can't be taken up.")
	case offer.Status == models.OfferLapsed || date.Now(ctx).After(offer.ExpiresAt):
		return offer, auth.Deny("This offer has ended: it can't be accepted after the deadline.")
	case Waiting(offer):
		return offer, auth.Deny("A payment request is already waiting on your phone.")
	}

	return offer, nil
}

// PayOffer accepts an offer by sending the acceptance fee prompt to a phone.
// The place is the applicant's once the payment lands (AcceptPaid). An
// intake with no acceptance fee accepts the offer straight away.
func PayOffer(r *web.Request, application models.Application, channel models.PaymentChannel, phone string) error {
	return db.Transaction(r, func(ctx context.Context) error {
		offer, err := openOffer(ctx, application.ID)
		if err != nil {
			return err
		}
		intake, err := model.Find[models.AdmissionIntake](ctx, application.AdmissionIntakeID)
		if err != nil {
			return err
		}
		if intake.AcceptanceFee <= 0 {
			return accept(ctx, offer, nil)
		}
		payment, err := payments.Pay(ctx, application.UserID, channel, phone, intake.AcceptanceFee, acceptanceMemo(application))
		if err != nil {
			return err
		}
		if err := model.Update(ctx, &offer, db.Values{"payment_id": payment.ID}); err != nil {
			return err
		}

		return audit.Record(r.WithContext(ctx), audit.Entry{
			Action:  "offer.fee_requested",
			Subject: &audit.Subject{Type: OfferSubject, ID: offer.ID},
			After:   map[string]any{"payment_id": payment.ID, "channel": channel, "amount": payment.Amount},
		})
	})
}

// AcceptOffer takes up a place whose intake charges no acceptance fee.
func AcceptOffer(r *web.Request, application models.Application) error {
	return db.Transaction(r, func(ctx context.Context) error {
		offer, err := openOffer(ctx, application.ID)
		if err != nil {
			return err
		}
		intake, err := model.Find[models.AdmissionIntake](ctx, application.AdmissionIntakeID)
		if err != nil {
			return err
		}
		if intake.AcceptanceFee > 0 {
			return auth.Deny("Pay the acceptance fee to accept this offer.")
		}

		return accept(ctx, offer, nil)
	})
}

// CheckOffer asks the provider about an acceptance fee still waiting on the
// phone.
func CheckOffer(ctx context.Context, offer models.Offer) error {
	if !Waiting(offer) {
		return nil
	}
	_, err := payments.Check(ctx, *offer.Payment)

	return err
}

// CancelOfferPayment stops an acceptance fee prompt the applicant gave up on.
func CancelOfferPayment(ctx context.Context, offer models.Offer) error {
	if !Waiting(offer) {
		return ledger.ErrSettled
	}
	_, err := payments.Cancel(ctx, *offer.Payment)

	return err
}

// AcceptPaid accepts the offer an acceptance fee was paid for. The fee is
// charged to the applicant's ledger with it, so the payment leaves them
// owing nothing. An offer whose deadline passed while the prompt waited is
// still accepted: the applicant paid in time.
func AcceptPaid(ctx context.Context, paymentID int64) error {
	offer, err := model.Query[models.Offer]().WhereEq("payment_id", paymentID).LockForUpdate().First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil || offer.Status != models.OfferPending {
		return err
	}
	payment, err := model.Find[models.Payment](ctx, paymentID)
	if err != nil {
		return err
	}
	application, err := model.Find[models.Application](ctx, offer.ApplicationID)
	if err != nil {
		return err
	}
	if err := ledger.Charge(ctx, payment.UserID, payment.Amount, acceptanceMemo(application)); err != nil {
		return err
	}

	return accept(ctx, offer, &payment)
}

func accept(ctx context.Context, offer models.Offer, payment *models.Payment) error {
	before := offer
	if err := model.Update(ctx, &offer, db.Values{"status": models.OfferAccepted, "accepted_at": date.Now(ctx)}); err != nil {
		return err
	}
	if offer.Kind == models.OfferWaitlist {
		if _, err := model.Query[models.Application]().WhereEq("id", offer.ApplicationID).WhereEq("status", models.ApplicationWaitlisted).
			Update(ctx, db.Values{"status": models.ApplicationAdmitted}); err != nil {
			return err
		}
	}
	after := map[string]any{"status": offer.Status}
	if payment != nil {
		after["payment_id"] = payment.ID
	}

	return audit.System(ctx, audit.Entry{
		Action:  "offer.accepted",
		Subject: &audit.Subject{Type: OfferSubject, ID: offer.ID},
		Before:  map[string]any{"status": before.Status}, After: after,
	})
}

// DeclineOffer gives the place up. It can't be taken back.
func DeclineOffer(r *web.Request, application models.Application, reason *string) error {
	return db.Transaction(r, func(ctx context.Context) error {
		offer, err := openOffer(ctx, application.ID)
		if err != nil {
			return err
		}
		if err := model.Update(ctx, &offer, db.Values{
			"status": models.OfferDeclined, "declined_at": date.Now(ctx), "decline_reason": reason,
		}); err != nil {
			return err
		}

		return audit.Record(r.WithContext(ctx), audit.Entry{
			Action:  "offer.declined",
			Subject: &audit.Subject{Type: OfferSubject, ID: offer.ID},
			Before:  map[string]any{"status": models.OfferPending},
			After:   map[string]any{"status": offer.Status, "reason": reason},
		})
	})
}

// LapseOffers ends the offers left unpaid past their deadline. An offer
// whose payment prompt is still waiting is left for the next run, so a
// payment made in time still takes the place. It returns how many lapsed.
func LapseOffers(ctx context.Context) (int, error) {
	lapsed := 0
	var failed []error
	due := model.Query[models.Offer]().WhereEq("status", models.OfferPending).Where("expires_at", "<", date.Now(ctx)).
		WhereRaw("not exists (select 1 from payments p where p.id = offers.payment_id and p.status = ?)", models.PaymentPending)
	for offer, err := range due.LazyByID(ctx, 100) {
		if err != nil {
			return lapsed, errors.Join(append(failed, err)...)
		}
		if err := lapse(ctx, offer.ID); err != nil {
			slog.ErrorContext(ctx, "admissions: couldn't lapse an offer", "offer_id", offer.ID, "error", err)
			failed = append(failed, fmt.Errorf("offer %d: %w", offer.ID, err))
			continue
		}
		lapsed++
	}

	return lapsed, errors.Join(failed...)
}

func lapse(ctx context.Context, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		offer, err := model.Query[models.Offer]().With("payment").WhereEq("id", id).LockForUpdate().Sole(ctx)
		if err != nil || offer.Status != models.OfferPending || Waiting(offer) {
			return err
		}
		if err := model.Update(ctx, &offer, db.Values{"status": models.OfferLapsed, "lapsed_at": date.Now(ctx)}); err != nil {
			return err
		}

		return audit.System(ctx, audit.Entry{
			Action:  "offer.lapsed",
			Subject: &audit.Subject{Type: OfferSubject, ID: offer.ID},
			Before:  map[string]any{"status": models.OfferPending},
			After:   map[string]any{"status": offer.Status},
		})
	})
}

func acceptanceMemo(application models.Application) string {
	memo := "Acceptance fee"
	if application.Number != nil {
		memo += " · " + *application.Number
	}

	return memo
}
