package ledger

import (
	"context"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

type RowState string

const (
	RowPaid     RowState = "paid"
	RowOverdue  RowState = "overdue"
	RowDue      RowState = "due"
	RowUpcoming RowState = "upcoming"
)

// Row is one instalment of an invoice, with the discounts and penalties
// that fall on it.
type Row struct {
	InvoiceID int64                `json:"invoice_id"`
	Label     string               `json:"label"`
	DueOn     date.Date            `json:"due_on"`
	Charged   int64                `json:"charged"`
	Amount    int64                `json:"amount"`
	Paid      int64                `json:"paid"`
	Left      int64                `json:"left"`
	State     RowState             `json:"state"`
	Discounts []models.InvoiceLine `json:"discounts"`
	Penalties []models.InvoiceLine `json:"penalties"`
}

// Statement is a person's fees for a year: each instalment with what is
// still owed on it, and the payments that went towards them.
type Statement struct {
	Invoices  []models.Invoice `json:"invoices"`
	Rows      []Row            `json:"rows"`
	Total     int64            `json:"total"`
	Discounts int64            `json:"discounts"`
	Paid      int64            `json:"paid"`
	Left      int64            `json:"left"`
	DueNow    int64            `json:"due_now"`
	Balance   int64            `json:"balance"`
	Receipts  []models.Payment `json:"receipts"`
}

// For builds a person's statement for an academic year. Payments clear the
// oldest instalments first, across all of the person's open invoices, so a
// row is paid once everything due before it is paid.
func For(ctx context.Context, userID, academicYearID int64) (Statement, error) {
	statement := Statement{Rows: []Row{}, Receipts: []models.Payment{}}
	all, err := model.Query[models.Invoice]().With("lines", "programme", "academic_year").
		WhereEq("user_id", userID).WhereEq("status", models.InvoiceOpen).OrderBy("issued_on").Get(ctx)
	if err != nil {
		return statement, err
	}

	var rows []Row
	for _, invoice := range all {
		byPosition := map[int16]*Row{}
		var order []int16
		lines := slices.Clone(invoice.Lines)
		slices.SortFunc(lines, func(a, b models.InvoiceLine) int { return int(a.Position - b.Position) })
		for _, line := range lines {
			row, ok := byPosition[line.Position]
			if !ok {
				row = &Row{InvoiceID: invoice.ID, DueOn: line.DueOn, Discounts: []models.InvoiceLine{}, Penalties: []models.InvoiceLine{}}
				byPosition[line.Position] = row
				order = append(order, line.Position)
			}
			row.Amount += line.Amount
			switch {
			case line.Kind == models.LineDiscount || line.ScholarshipAwardID != nil:
				row.Discounts = append(row.Discounts, line)
			case line.Kind == models.LineCharge:
				row.Label, row.Charged, row.DueOn = line.Label, row.Charged+line.Amount, line.DueOn
			case line.Kind == models.LinePenalty:
				row.Penalties = append(row.Penalties, line)
			}
		}
		for _, position := range order {
			rows = append(rows, *byPosition[position])
		}
		if invoice.AcademicYearID == academicYearID {
			invoice.Lines = nil
			statement.Invoices = append(statement.Invoices, invoice)
		}
	}
	slices.SortStableFunc(rows, func(a, b Row) int { return a.DueOn.DaysUntil(b.DueOn) * -1 })

	balance, err := Balance(ctx, userID)
	if err != nil {
		return statement, err
	}
	var charged int64
	for _, row := range rows {
		charged += row.Amount
	}
	credit := max(0, charged-balance)

	today := date.Today(ctx)
	for i := range rows {
		row := &rows[i]
		row.Paid = min(credit, max(0, row.Amount))
		credit -= row.Paid
		row.Left = row.Amount - row.Paid
		switch {
		case row.Left <= 0:
			row.State = RowPaid
		case row.DueOn.Before(today):
			row.State = RowOverdue
		case row.DueOn == today:
			row.State = RowDue
		default:
			row.State = RowUpcoming
		}
	}

	years := map[int64]int64{}
	for _, invoice := range all {
		years[invoice.ID] = invoice.AcademicYearID
	}
	for _, row := range rows {
		if years[row.InvoiceID] != academicYearID {
			continue
		}
		statement.Rows = append(statement.Rows, row)
		statement.Total += row.Charged
		statement.Paid += row.Paid
		statement.Left += row.Left
		for _, d := range row.Discounts {
			statement.Discounts -= d.Amount
		}
		for _, p := range row.Penalties {
			statement.Total += p.Amount
		}
		if row.State == RowOverdue || row.State == RowDue {
			statement.DueNow += row.Left
		}
	}
	statement.Balance = balance

	receipts, err := model.Query[models.Payment]().
		WhereEq("user_id", userID).WhereEq("status", models.PaymentSucceeded).OrderByDesc("paid_at").Get(ctx)
	if err != nil {
		return statement, err
	}
	statement.Receipts = append(statement.Receipts, receipts...)

	return statement, nil
}
