package admissions

import (
	"context"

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

// PayFee sends the application fee prompt to a phone. The application is
// submitted as soon as the payment succeeds (SubmitPaid), so a complete
// application is checked here, before anything is charged.
func PayFee(r *web.Request, application models.Application, channel models.PaymentChannel, phone string) (models.Payment, error) {
	var payment models.Payment
	err := db.Transaction(r, func(ctx context.Context) error {
		current, err := model.Query[models.Application]().With("intake", "choices", "documents").
			WhereEq("id", application.ID).LockForUpdate().Sole(ctx)
		if err != nil {
			return err
		}
		if err := Editable(ctx, current); err != nil {
			return err
		}
		if missing := Missing(current); len(missing) > 0 {
			return NotReady{missing[0]}
		}
		if current.Intake.FormFee <= 0 {
			return auth.Deny("This intake has no application fee.")
		}

		payment, err = payments.Pay(ctx, current.UserID, channel, phone, current.Intake.FormFee, feeMemo(current))
		if err != nil {
			return err
		}
		if err := model.Update(ctx, &current, db.Values{"fee_payment_id": payment.ID}); err != nil {
			return err
		}

		return audit.Record(r.WithContext(ctx), audit.Entry{
			Action:  "application.fee_requested",
			Subject: &audit.Subject{Type: ApplicationSubject, ID: current.ID},
			After:   map[string]any{"payment_id": payment.ID, "channel": channel, "amount": payment.Amount},
		})
	})

	return payment, err
}

// CheckFee asks the provider about a fee payment still waiting for the
// phone, and reports whether it settled.
func CheckFee(ctx context.Context, application models.Application) (bool, error) {
	if application.FeePaymentID == nil || application.Status != models.ApplicationDraft {
		return false, nil
	}
	payment, err := model.Find[models.Payment](ctx, *application.FeePaymentID)
	if err != nil || payment.Status != models.PaymentPending {
		return false, err
	}
	checked, err := payments.Check(ctx, payment)

	return checked.Status != models.PaymentPending, err
}

// SubmitPaid submits the application a fee payment was for, once it lands.
// The fee is charged to the applicant's ledger with it, so the payment
// leaves them owing nothing. A draft whose intake closed while the prompt
// waited is still submitted: the applicant paid in time.
func SubmitPaid(ctx context.Context, paymentID int64) error {
	application, err := model.Query[models.Application]().With("intake").
		WhereEq("fee_payment_id", paymentID).LockForUpdate().First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil || application.Status != models.ApplicationDraft {
		return err
	}
	payment, err := model.Find[models.Payment](ctx, paymentID)
	if err != nil {
		return err
	}
	if err := ledger.Charge(ctx, application.UserID, payment.Amount, feeMemo(application)); err != nil {
		return err
	}

	before := application
	if err := model.Update(ctx, &application, db.Values{
		"status": models.ApplicationSubmitted, "submitted_at": date.Now(ctx),
	}); err != nil {
		return err
	}

	return audit.System(ctx, audit.Entry{
		Action:  "application.submitted",
		Subject: &audit.Subject{Type: ApplicationSubject, ID: application.ID},
		Before:  before, After: application,
	})
}

// CancelFee stops a fee prompt the applicant gave up on.
func CancelFee(ctx context.Context, application models.Application) error {
	if application.FeePaymentID == nil {
		return ledger.ErrSettled
	}
	payment, err := model.Find[models.Payment](ctx, *application.FeePaymentID)
	if err != nil {
		return err
	}
	_, err = payments.Cancel(ctx, payment)

	return err
}

func feeMemo(application models.Application) string {
	memo := "Application fee"
	if application.Number != nil {
		memo += " · " + *application.Number
	}

	return memo
}
