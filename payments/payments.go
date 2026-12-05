// Package payments takes fee payments from students: a mobile money prompt
// through the configured gateway, or a bank slip the bursary confirms. Every
// payment lands in the ledger, which keeps what each person owes.
package payments

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/audit"
	"app/ledger"
	"app/mobilemoney"
	"app/models"
	"app/services"
	"app/uploads"
)

// Minimum is the smallest amount a student may pay, unless less is left.
const Minimum = 5000

// Expiry is how long a mobile money prompt waits for the payer.
const Expiry = 5 * time.Minute

var (
	ErrAmount    = errors.New("payments: the amount is below the minimum or above what is left")
	ErrDuplicate = errors.New("payments: this bank slip was already sent")
)

// Mobile is the channels that take a prompt on a phone.
var Mobile = []models.PaymentChannel{models.ChannelMTN, models.ChannelOrange}

// CheckAmount allows from Minimum, or everything left when that is less, up
// to what is left to pay.
func CheckAmount(amount, left int64) error {
	if left <= 0 || amount > left || amount < min(Minimum, left) {
		return ErrAmount
	}

	return nil
}

// Left is what the user still owes, less the payments already waiting to
// settle, so two payments can't both cover the same amount. Application and
// acceptance fee prompts are left out: those fees are charged only once paid.
func Left(ctx context.Context, userID int64) (int64, error) {
	balance, err := ledger.Balance(ctx, userID)
	if err != nil {
		return 0, err
	}
	type sum struct {
		Total int64 `db:"total"`
	}
	rows, err := db.Select[sum](ctx, `select coalesce(sum(amount), 0)::bigint as total from payments
		where user_id = ? and status = ? and not exists (select 1 from applications a where a.fee_payment_id = payments.id)
		and not exists (select 1 from offers o where o.payment_id = payments.id)`,
		userID, models.PaymentPending)
	if err != nil || len(rows) == 0 {
		return balance, err
	}

	return balance - rows[0].Total, nil
}

// reserve takes the user's payment lock for the rest of the transaction and
// checks the amount against what is left, so concurrent requests are
// checked one after the other.
func reserve(ctx context.Context, userID, amount int64) error {
	if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(hashtext(?))", "payments:user:"+strconv.FormatInt(userID, 10)); err != nil {
		return err
	}
	left, err := Left(ctx, userID)
	if err != nil {
		return err
	}

	return CheckAmount(amount, left)
}

// Pay starts a mobile money payment: the payment is recorded pending and the
// gateway sends the prompt to the phone.
func Pay(ctx context.Context, userID int64, channel models.PaymentChannel, phone string, amount int64, purpose string) (models.Payment, error) {
	payment, err := pending(ctx, userID, channel, phone, amount, purpose)
	if err != nil {
		return payment, err
	}

	return prompt(ctx, payment)
}

// PayBalance is Pay towards what the user owes: it refuses an amount above
// what is left once waiting payments are counted. The prompt goes out after
// the payment is recorded, so the lock isn't held over the provider call.
func PayBalance(ctx context.Context, userID int64, channel models.PaymentChannel, phone string, amount int64, purpose string) (models.Payment, error) {
	var payment models.Payment
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := reserve(ctx, userID, amount); err != nil {
			return err
		}
		var err error
		payment, err = pending(ctx, userID, channel, phone, amount, purpose)

		return err
	})
	if err != nil {
		return payment, err
	}

	return prompt(ctx, payment)
}

func pending(ctx context.Context, userID int64, channel models.PaymentChannel, phone string, amount int64, purpose string) (models.Payment, error) {
	payment, err := ledger.Record(ctx, ledger.Receipt{UserID: userID, Amount: amount, Channel: channel})
	if err != nil {
		return payment, err
	}
	err = model.Update(ctx, &payment, db.Values{"phone": phone, "purpose": nonEmpty(purpose)})

	return payment, err
}

func prompt(ctx context.Context, payment models.Payment) (models.Payment, error) {
	values := db.Values{}
	reference, err := services.From(ctx).Payments.Request(ctx, mobilemoney.Prompt{
		PaymentID: payment.ID, Channel: payment.Channel, Phone: *payment.Phone, Amount: payment.Amount,
	})
	if err != nil {
		values["status"], values["failure_reason"] = models.PaymentFailed, "The provider didn't take the request. Try again."
	} else {
		values["reference"] = reference
	}
	err = model.Update(ctx, &payment, values)

	return payment, err
}

// Check asks the gateway about a pending mobile money payment and settles
// it, expiring a prompt the payer never answered.
func Check(ctx context.Context, payment models.Payment) (models.Payment, error) {
	if payment.Status != models.PaymentPending || !slices.Contains(Mobile, payment.Channel) {
		return payment, nil
	}
	outcome, err := services.From(ctx).Payments.Status(ctx, payment)
	if err != nil {
		return payment, err
	}
	if outcome.Status == models.PaymentPending && date.Now(ctx).Sub(payment.CreatedAt) >= Expiry {
		outcome = mobilemoney.Outcome{Status: models.PaymentExpired, Reason: "The prompt wasn't approved in time. Nothing was taken from your account."}
	}

	checked, err := finish(ctx, payment, outcome)
	if errors.Is(err, ledger.ErrSettled) {
		return model.Find[models.Payment](ctx, payment.ID)
	}

	return checked, err
}

// Cancel stops a mobile money payment the payer gave up on.
func Cancel(ctx context.Context, payment models.Payment) (models.Payment, error) {
	if payment.Status != models.PaymentPending || !slices.Contains(Mobile, payment.Channel) {
		return payment, ledger.ErrSettled
	}

	return finish(ctx, payment, mobilemoney.Outcome{Status: models.PaymentFailed, Reason: "You cancelled this payment."})
}

func finish(ctx context.Context, payment models.Payment, outcome mobilemoney.Outcome) (models.Payment, error) {
	if outcome.Status == models.PaymentPending {
		return payment, nil
	}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		settled, err := ledger.Settle(ctx, payment, outcome.Status)
		if err != nil {
			return err
		}
		payment = settled
		if outcome.Reason == "" {
			return nil
		}

		return model.Update(ctx, &payment, db.Values{"failure_reason": outcome.Reason})
	})

	return payment, err
}

// Sweep checks every pending mobile money payment, for when the payer left
// the page before it was confirmed. It reads them in batches, and a payment
// the provider can't answer for is logged and left for the next run, so it
// doesn't hold up the others.
func Sweep(ctx context.Context) (int, error) {
	settled := 0
	var failed []error
	pending := model.Query[models.Payment]().WhereEq("status", models.PaymentPending).
		WhereIn("channel", []any{models.ChannelMTN, models.ChannelOrange})
	for payment, err := range pending.LazyByID(ctx, 100) {
		if err != nil {
			return settled, errors.Join(append(failed, err)...)
		}
		checked, err := Check(ctx, payment)
		if err != nil {
			slog.ErrorContext(ctx, "payments: couldn't check a pending payment", "payment_id", payment.ID, "error", err)
			failed = append(failed, fmt.Errorf("payment %d: %w", payment.ID, err))
			continue
		}
		if checked.Status != models.PaymentPending {
			settled++
		}
	}

	return settled, errors.Join(failed...)
}

// Slip is a bank slip as a student sends it.
type Slip struct {
	File       *web.Upload
	Bank       string
	SlipNumber string
	PaidOn     date.Date
	Amount     int64
	Purpose    string
}

// Upload keeps a bank slip and records its payment pending until the
// bursary confirms it. A slip number already sent for that bank, and not
// rejected, is refused, and so is an amount above what is left once waiting
// payments are counted.
func Upload(r *web.Request, userID int64, slip Slip) (models.BankSlip, error) {
	number := strings.ToUpper(strings.Join(strings.Fields(slip.SlipNumber), " "))
	var stored models.BankSlip
	var file models.StoredFile
	err := db.Transaction(r, func(ctx context.Context) error {
		tx := r.WithContext(ctx)
		if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(hashtext(?))", "bank-slip:"+strings.ToLower(slip.Bank)+":"+number); err != nil {
			return err
		}
		taken, err := model.Query[models.BankSlip]().WhereEq("bank", slip.Bank).WhereEq("slip_number", number).
			WhereIn("status", []any{models.SlipPending, models.SlipConfirmed}).Exists(ctx)
		if err != nil {
			return err
		}
		if taken {
			return ErrDuplicate
		}
		if err := reserve(ctx, userID, slip.Amount); err != nil {
			return err
		}

		payment, err := ledger.Record(ctx, ledger.Receipt{UserID: userID, Amount: slip.Amount, Channel: models.ChannelBank})
		if err != nil {
			return err
		}
		if err := model.Update(ctx, &payment, db.Values{"purpose": nonEmpty(slip.Purpose)}); err != nil {
			return err
		}
		if file, err = uploads.Store(tx, slip.File, "bank-slips"); err != nil {
			return err
		}
		stored = models.BankSlip{
			UserID: userID, PaymentID: payment.ID, StoredFileID: file.ID,
			Bank: slip.Bank, SlipNumber: number, PaidOn: slip.PaidOn, Status: models.SlipPending,
		}

		return model.Create(ctx, &stored)
	})
	if err != nil {
		uploads.Discard(r, file)
	}

	return stored, err
}

// MayReview allows the Bursar and their deputy to confirm and reject slips.
func MayReview(r *web.Request) error {
	return auth.Authorize(r, access.CanUniversityWide(r, models.Finance, models.Approve))
}

// Confirm posts a slip's payment to the ledger once it is on the bank
// statement, which also lifts any fee hold it pays off.
func Confirm(r *web.Request, slip models.BankSlip) error {
	return review(r, slip, models.SlipConfirmed, models.PaymentSucceeded, nil)
}

// Reject turns a slip down with the reason the student sees.
func Reject(r *web.Request, slip models.BankSlip, reason string) error {
	return review(r, slip, models.SlipRejected, models.PaymentFailed, &reason)
}

// Withdraw lets a student take back a slip still waiting, to send a better
// one.
func Withdraw(r *web.Request, slip models.BankSlip) error {
	reason := "Replaced by the student."

	return review(r, slip, models.SlipWithdrawn, models.PaymentFailed, &reason)
}

func review(r *web.Request, slip models.BankSlip, to models.SlipStatus, status models.PaymentStatus, reason *string) error {
	return db.Transaction(r, func(ctx context.Context) error {
		tx := r.WithContext(ctx)
		current, err := model.Query[models.BankSlip]().WhereEq("id", slip.ID).LockForUpdate().Sole(ctx)
		if err != nil {
			return err
		}
		if current.Status != models.SlipPending {
			return auth.Deny("This slip was already dealt with.")
		}
		payment, err := model.Find[models.Payment](ctx, current.PaymentID)
		if err != nil {
			return err
		}
		if _, err := finish(ctx, payment, mobilemoney.Outcome{Status: status, Reason: deref(reason)}); err != nil {
			return err
		}

		before := current
		values := db.Values{"status": to, "reject_reason": reason}
		if to != models.SlipWithdrawn {
			user := models.CurrentUser(tx)
			values["reviewed_by_id"], values["reviewed_at"] = user.ID, date.Now(ctx)
		}
		if err := model.Update(ctx, &current, values); err != nil {
			return err
		}

		return audit.Record(tx, audit.Entry{
			Action:  "bank_slip." + string(to),
			Subject: &audit.Subject{Type: "bank_slip", ID: current.ID},
			Before:  before, After: current,
		})
	})
}

func nonEmpty(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}

	return &s
}

func deref(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}
