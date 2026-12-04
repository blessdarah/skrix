// Package holds places and lifts the holds that stop a person registering,
// seeing results or getting documents. Financial holds follow each fee
// structure's rules: Review places one once an instalment is unpaid past the
// grace period and lifts it once the balance is paid.
package holds

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/audit"
	"app/ledger"
	"app/models"
)

var ErrLifted = errors.New("holds: the hold is already lifted")

// Active is every hold a person is under now, oldest first.
func Active(ctx context.Context, userID int64) ([]models.Hold, error) {
	return model.Query[models.Hold]().WhereEq("user_id", userID).WhereNull("lifted_at").OrderBy("placed_at").Get(ctx)
}

// Has reports whether a person is under a hold that blocks something, such
// as registration or results.
func Has(ctx context.Context, userID int64, block models.HoldBlock) (bool, error) {
	active, err := Active(ctx, userID)
	if err != nil {
		return false, err
	}

	return slices.ContainsFunc(active, func(h models.Hold) bool { return slices.Contains(h.Blocks.V, block) }), nil
}

// Place puts a person under a hold that someone decided on, such as a
// missing document.
func Place(ctx context.Context, hold models.Hold, by models.User) (models.Hold, error) {
	hold.PlacedByID, hold.FeeStructureID = &by.ID, nil
	if err := model.Create(ctx, &hold); err != nil {
		return hold, err
	}

	return hold, logged(ctx, "holds.placed", hold, &by, nil, hold)
}

// Lift ends a hold, with the reason, on behalf of a person.
func Lift(ctx context.Context, hold models.Hold, reason string, by models.User) (models.Hold, error) {
	return hold, lift(ctx, &hold, reason, &by)
}

func lift(ctx context.Context, hold *models.Hold, reason string, by *models.User) error {
	before := *hold
	values := db.Values{"lifted_at": date.Now(ctx), "lift_reason": reason}
	if by != nil {
		values["lifted_by_id"] = by.ID
	}
	n, err := model.Query[models.Hold]().WhereEq("id", hold.ID).WhereNull("lifted_at").Update(ctx, values)
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrLifted
	}
	if *hold, err = model.Query[models.Hold]().WhereEq("id", hold.ID).Sole(ctx); err != nil {
		return err
	}

	return logged(ctx, "holds.lifted", *hold, by, before, *hold)
}

// Review applies each fee structure's hold rule to a person's open invoices:
// an instalment still unpaid past the structure's grace period, owing at
// least its minimum balance, places a financial hold; paying it lifts the
// hold. A hold a person lifted stays lifted until a later instalment falls
// overdue.
func Review(ctx context.Context, userID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(?)", userID); err != nil {
			return err
		}

		invoices, err := model.Query[models.Invoice]().With("fee_structure").
			WhereEq("user_id", userID).WhereEq("status", models.InvoiceOpen).WhereNotNull("fee_structure_id").Get(ctx)
		if err != nil {
			return err
		}
		statements := map[int64]ledger.Statement{}
		today := date.Today(ctx)
		for _, invoice := range invoices {
			statement, ok := statements[invoice.AcademicYearID]
			if !ok {
				if statement, err = ledger.For(ctx, userID, invoice.AcademicYearID); err != nil {
					return err
				}
				statements[invoice.AcademicYearID] = statement
			}
			if err := apply(ctx, userID, *invoice.FeeStructure, statement, invoice.ID, today); err != nil {
				return err
			}
		}

		return nil
	})
}

func apply(ctx context.Context, userID int64, structure models.FeeStructure, statement ledger.Statement, invoiceID int64, today date.Date) error {
	var owed int64
	var overdue []ledger.Row
	for _, row := range statement.Rows {
		if row.InvoiceID == invoiceID && row.Left > 0 && row.DueOn.AddDays(int(structure.HoldGraceDays)).Before(today) {
			owed += row.Left
			overdue = append(overdue, row)
		}
	}

	held, err := model.Query[models.Hold]().
		WhereEq("user_id", userID).WhereEq("fee_structure_id", structure.ID).OrderByDesc("placed_at").First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return err
	}
	found := err == nil
	active := found && held.LiftedAt == nil

	if owed == 0 || owed < structure.HoldMinBalance || len(structure.HoldBlocks.V) == 0 {
		if active {
			return lift(ctx, &held, "Paid", nil)
		}
		return nil
	}
	if active {
		return nil
	}

	latest := overdue[len(overdue)-1]
	startsOn := latest.DueOn.AddDays(int(structure.HoldGraceDays) + 1)
	if found && held.LiftedByID != nil && !date.Of(*held.LiftedAt).Before(startsOn) {
		return nil
	}

	hold := models.Hold{
		UserID: userID, Kind: models.HoldFinancial, Reason: latest.Label + " overdue",
		Blocks: db.NewJSON(structure.HoldBlocks.V), FeeStructureID: &structure.ID,
	}
	if err := model.Create(ctx, &hold); err != nil {
		return err
	}

	return logged(ctx, "holds.placed", hold, nil, nil, hold)
}

// Sweep reviews everyone with an open invoice, so holds start once a grace
// period ends even when nobody pays.
func Sweep(ctx context.Context) (int, error) {
	type person struct {
		UserID int64 `db:"user_id"`
	}
	var reviewed int
	var failed []error
	for after := int64(0); ; {
		people, err := db.Select[person](ctx, "select distinct user_id from invoices where status = ? and fee_structure_id is not null and user_id > ? order by user_id limit ?", models.InvoiceOpen, after, sweepBatch)
		if err != nil {
			return reviewed, errors.Join(append(failed, err)...)
		}
		for _, p := range people {
			if err := Review(ctx, p.UserID); err != nil {
				slog.ErrorContext(ctx, "holds: couldn't review a person's holds", "user_id", p.UserID, "error", err)
				failed = append(failed, fmt.Errorf("user %d: %w", p.UserID, err))
				continue
			}
			reviewed++
		}
		if len(people) < sweepBatch {
			return reviewed, errors.Join(failed...)
		}
		after = people[len(people)-1].UserID
	}
}

const sweepBatch = 100

func logged(ctx context.Context, action string, hold models.Hold, by *models.User, before, after any) error {
	return audit.System(ctx, audit.Entry{
		Action: action, Subject: &audit.Subject{Type: "hold", ID: hold.ID}, Actor: by, Before: before, After: after,
	})
}
