// Package ledger keeps what each person owes and has paid. Invoices post
// charges, succeeded payments post credits, and a balance is the sum of a
// person's entries. Entries are never changed: corrections are adjustments.
package ledger

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

var (
	ErrNotApproved   = errors.New("ledger: the fee structure isn't approved")
	ErrNotCovered    = errors.New("ledger: the fee structure doesn't price this programme level")
	ErrSettled       = errors.New("ledger: the payment is already settled")
	ErrRefundTooHigh = errors.New("ledger: a refund can't be more than the credit held")
	ErrReference     = errors.New("ledger: the channel reference belongs to a different payment")
)

// Issue invoices a person for the year under an approved fee structure: one
// line per instalment, its share of the items their programme pays. Issuing
// again returns the invoice already issued, so a retried matriculation never
// bills twice.
func Issue(ctx context.Context, user models.User, structure models.FeeStructure, programmeID int64, level int16, category models.Category, issuedBy *int64) (models.Invoice, error) {
	var invoice models.Invoice
	err := db.Transaction(ctx, func(ctx context.Context) error {
		current, err := model.Query[models.FeeStructure]().WhereEq("id", structure.ID).LockForUpdate().Sole(ctx)
		if err != nil {
			return err
		}
		if current.Status != models.FeeStructureApproved {
			return ErrNotApproved
		}

		existing, err := model.Query[models.Invoice]().WhereEq("user_id", user.ID).WhereEq("fee_structure_id", current.ID).First(ctx)
		if err == nil {
			invoice = existing
			return nil
		}
		if !db.IsNotFound(err) {
			return err
		}

		if err := model.Load(ctx, &current, "academic_year", "items", "instalments", "coverages"); err != nil {
			return err
		}
		if !slices.ContainsFunc(current.Coverages, func(c models.FeeCoverage) bool {
			return c.ProgrammeID == programmeID && c.Level == level
		}) {
			return ErrNotCovered
		}

		invoice = models.Invoice{
			Number:         placeholder(),
			UserID:         user.ID,
			AcademicYearID: current.AcademicYearID,
			FeeStructureID: &current.ID,
			ProgrammeID:    &programmeID,
			Level:          &level,
			Category:       category,
			Status:         models.InvoiceOpen,
			IssuedOn:       date.Today(ctx),
			IssuedByID:     issuedBy,
		}
		if err := model.Create(ctx, &invoice); err != nil {
			return err
		}
		number := fmt.Sprintf("INV-%02d-%06d", current.AcademicYear.StartsOn.Year%100, invoice.ID)
		if err := model.Update(ctx, &invoice, db.Values{"number": number}); err != nil {
			return err
		}

		for _, line := range instalmentLines(current, programmeID, category) {
			line.InvoiceID = invoice.ID
			if err := model.Create(ctx, &line); err != nil {
				return err
			}
			if err := post(ctx, models.LedgerEntry{
				UserID: user.ID, Kind: models.EntryCharge, Amount: line.Amount,
				InvoiceID: &invoice.ID, InvoiceLineID: &line.ID, CreatedByID: issuedBy,
			}); err != nil {
				return err
			}
		}

		return nil
	})

	return invoice, err
}

// instalmentLines splits the items a programme pays across the instalments
// by their shares. The last instalment takes what rounding leaves, so the
// lines always add up to the total.
func instalmentLines(structure models.FeeStructure, programmeID int64, category models.Category) []models.InvoiceLine {
	var total int64
	for _, item := range structure.Items {
		if item.Optional || (len(item.OnlyProgrammeIDs.V) > 0 && !slices.Contains(item.OnlyProgrammeIDs.V, programmeID)) {
			continue
		}
		total += Amount(item, category)
	}

	instalments := slices.Clone(structure.Instalments)
	slices.SortFunc(instalments, func(a, b models.FeeInstalment) int { return int(a.Position - b.Position) })
	lines := make([]models.InvoiceLine, len(instalments))
	var assigned int64
	for i, instalment := range instalments {
		amount := total * int64(instalment.Share) / 100
		if i == len(instalments)-1 {
			amount = total - assigned
		}
		assigned += amount
		lines[i] = models.InvoiceLine{
			Label: instalment.Name, Kind: models.LineCharge, Amount: amount, DueOn: instalment.DueOn, Position: int16(i),
		}
	}

	return lines
}

// Amount is what an item costs a student of the category.
func Amount(item models.FeeItem, category models.Category) int64 {
	switch category {
	case models.CategoryCEMAC:
		return item.AmountCEMAC
	case models.CategoryInternational:
		return item.AmountInternational
	default:
		return item.AmountNational
	}
}

// Receipt is a payment as a channel reports it.
type Receipt struct {
	UserID     int64
	Amount     int64
	Channel    models.PaymentChannel
	Reference  *string
	Status     models.PaymentStatus
	RecordedBy *int64
}

// Record stores a payment, pending until its channel confirms it, or
// settled at once for cash and confirmed bank slips. A reference the channel
// already reported returns the payment recorded for it, since providers
// retry, unless it was for another person or amount.
func Record(ctx context.Context, receipt Receipt) (models.Payment, error) {
	var payment models.Payment
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if receipt.Reference != nil {
			existing, err := model.Query[models.Payment]().
				WhereEq("channel", receipt.Channel).WhereEq("reference", *receipt.Reference).LockForUpdate().First(ctx)
			if err == nil {
				if existing.UserID != receipt.UserID || existing.Amount != receipt.Amount {
					return ErrReference
				}
				payment = existing
				return nil
			}
			if !db.IsNotFound(err) {
				return err
			}
		}

		payment = models.Payment{
			Number:       placeholder(),
			UserID:       receipt.UserID,
			Amount:       receipt.Amount,
			Channel:      receipt.Channel,
			Reference:    receipt.Reference,
			Status:       models.PaymentPending,
			RecordedByID: receipt.RecordedBy,
		}
		if err := model.Create(ctx, &payment); err != nil {
			return err
		}
		number := fmt.Sprintf("RCP-%02d-%06d", date.Today(ctx).Year%100, payment.ID)
		if err := model.Update(ctx, &payment, db.Values{"number": number}); err != nil {
			return err
		}
		if receipt.Status == "" || receipt.Status == models.PaymentPending {
			return nil
		}

		return settle(ctx, &payment, receipt.Status)
	})

	return payment, err
}

// Settle moves a pending payment to succeeded, failed or expired. Settling
// it again to the same state does nothing; to a different state, it fails.
func Settle(ctx context.Context, payment models.Payment, status models.PaymentStatus) (models.Payment, error) {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		current, err := model.Query[models.Payment]().WhereEq("id", payment.ID).LockForUpdate().Sole(ctx)
		if err != nil {
			return err
		}
		payment = current
		if current.Status == status {
			return nil
		}
		if current.Status != models.PaymentPending {
			return ErrSettled
		}

		return settle(ctx, &payment, status)
	})

	return payment, err
}

func settle(ctx context.Context, payment *models.Payment, status models.PaymentStatus) error {
	values := db.Values{"status": status}
	if status == models.PaymentSucceeded {
		values["paid_at"] = date.Now(ctx)
	}
	if err := model.Update(ctx, payment, values); err != nil {
		return err
	}
	if status != models.PaymentSucceeded {
		return nil
	}

	err := post(ctx, models.LedgerEntry{
		UserID: payment.UserID, Kind: models.EntryPayment, Amount: -payment.Amount,
		PaymentID: &payment.ID, CreatedByID: payment.RecordedByID,
	})
	if err != nil {
		return err
	}

	return event.Dispatch(ctx, events.PaymentSucceeded{UserID: payment.UserID, PaymentID: payment.ID})
}

// Adjust corrects a balance with a reason: positive to charge more, negative
// to credit.
func Adjust(ctx context.Context, userID, amount int64, memo string, by int64) error {
	return post(ctx, models.LedgerEntry{UserID: userID, Kind: models.EntryAdjustment, Amount: amount, Memo: &memo, CreatedByID: &by})
}

// Charge bills a person for something outside a fee structure, such as an
// application fee.
func Charge(ctx context.Context, userID, amount int64, memo string) error {
	return post(ctx, models.LedgerEntry{UserID: userID, Kind: models.EntryCharge, Amount: amount, Memo: &memo})
}

// Refund pays back credit a person holds, such as an overpayment.
func Refund(ctx context.Context, userID, amount int64, memo string, by int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(?)", userID); err != nil {
			return err
		}
		balance, err := Balance(ctx, userID)
		if err != nil {
			return err
		}
		if amount <= 0 || balance+amount > 0 {
			return ErrRefundTooHigh
		}

		return post(ctx, models.LedgerEntry{UserID: userID, Kind: models.EntryRefund, Amount: amount, Memo: &memo, CreatedByID: &by})
	})
}

// AddLines adds lines to an issued invoice and posts each to the ledger: a
// discount as a credit, anything else as a charge.
func AddLines(ctx context.Context, invoice models.Invoice, lines []models.InvoiceLine, by *int64) error {
	for _, line := range lines {
		line.InvoiceID = invoice.ID
		if err := model.Create(ctx, &line); err != nil {
			return err
		}
		kind := models.EntryCharge
		if line.Kind == models.LineDiscount {
			kind = models.EntryAdjustment
		}
		if err := post(ctx, models.LedgerEntry{
			UserID: invoice.UserID, Kind: kind, Amount: line.Amount,
			InvoiceID: &invoice.ID, InvoiceLineID: &line.ID, CreatedByID: by,
		}); err != nil {
			return err
		}
	}

	return nil
}

func post(ctx context.Context, entry models.LedgerEntry) error {
	entry.PostedAt = date.Now(ctx)

	return model.Create(ctx, &entry)
}

// placeholder holds a record's unique number until its ID gives it the real
// one; random so two records created in the same instant never collide.
func placeholder() string {
	return "P-" + rand.Text()
}

// Balance is what a person owes; negative when they hold credit.
func Balance(ctx context.Context, userID int64) (int64, error) {
	type sum struct {
		Total int64 `db:"total"`
	}
	rows, err := db.Select[sum](ctx, "select coalesce(sum(amount), 0)::bigint as total from ledger_entries where user_id = ?", userID)
	if err != nil || len(rows) == 0 {
		return 0, err
	}

	return rows[0].Total, nil
}
