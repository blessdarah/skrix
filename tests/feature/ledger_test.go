package feature_test

import (
	"errors"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/ledger"
	"app/models"
	"app/tests"
)

type ledgerFixture struct {
	structure models.FeeStructure
	programme models.Programme
	student   models.User
}

// approvedFees prices L200 of a programme at 150,000 XAF for nationals,
// due 60% ten days ago and 40% in two months.
func approvedFees(t *testing.T, client *laraveltest.Client) ledgerFixture {
	t.Helper()

	ctx := client.Context()
	programme := client.Create(factories.Programme)
	other := client.Create(factories.Programme)
	structure := client.Create(factories.FeeStructure, func(s *models.FeeStructure) { s.Status = models.FeeStructureApproved })
	today := date.Today(ctx)
	rows := []any{
		&models.FeeItem{FeeStructureID: structure.ID, Name: "Registration", AmountNational: 50000, AmountCEMAC: 50000, AmountInternational: 75000, Position: 0},
		&models.FeeItem{FeeStructureID: structure.ID, Name: "Tuition", AmountNational: 100000, AmountCEMAC: 150000, AmountInternational: 350000, Position: 1},
		&models.FeeItem{FeeStructureID: structure.ID, Name: "Lab fee", AmountNational: 15000, AmountCEMAC: 15000, AmountInternational: 25000, OnlyProgrammeIDs: db.NewJSON([]int64{other.ID}), Position: 2},
		&models.FeeItem{FeeStructureID: structure.ID, Name: "Hall fee", AmountNational: 120000, AmountCEMAC: 120000, AmountInternational: 180000, Optional: true, Position: 3},
		&models.FeeInstalment{FeeStructureID: structure.ID, Name: "First instalment", Share: 60, DueOn: today.AddDays(-10), Position: 0},
		&models.FeeInstalment{FeeStructureID: structure.ID, Name: "Second instalment", Share: 40, DueOn: today.AddDays(60), Position: 1},
		&models.FeeCoverage{FeeStructureID: structure.ID, ProgrammeID: programme.ID, Level: 200},
	}
	for _, row := range rows {
		var err error
		switch r := row.(type) {
		case *models.FeeItem:
			err = model.Create(ctx, r)
		case *models.FeeInstalment:
			err = model.Create(ctx, r)
		case *models.FeeCoverage:
			err = model.Create(ctx, r)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	student, _ := staffWith(t, client, "student", models.ScopeSelf, nil)

	return ledgerFixture{structure, programme, student}
}

func balance(t *testing.T, client *laraveltest.Client, userID int64) int64 {
	t.Helper()

	b, err := ledger.Balance(client.Context(), userID)
	if err != nil {
		t.Fatal(err)
	}

	return b
}

func statement(t *testing.T, client *laraveltest.Client, f ledgerFixture) ledger.Statement {
	t.Helper()

	s, err := ledger.For(client.Context(), f.student.ID, f.structure.AcademicYearID)
	if err != nil {
		t.Fatal(err)
	}

	return s
}

func TestAnInvoiceSplitsWhatTheProgrammePaysAcrossInstalments(t *testing.T) {
	client := tests.New(t)
	f := approvedFees(t, client)
	ctx := client.Context()

	invoice, err := ledger.Issue(ctx, f.student, f.structure, f.programme.ID, 200, models.CategoryNational, nil)
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("invoice_lines", db.Values{"invoice_id": invoice.ID, "label": "First instalment", "amount": 90000})
	client.AssertDatabaseHas("invoice_lines", db.Values{"invoice_id": invoice.ID, "label": "Second instalment", "amount": 60000})
	if got := balance(t, client, f.student.ID); got != 150000 {
		t.Fatalf("balance = %d, want 150000 without the optional hall fee or another programme's lab fee", got)
	}

	again, err := ledger.Issue(ctx, f.student, f.structure, f.programme.ID, 200, models.CategoryNational, nil)
	if err != nil || again.ID != invoice.ID {
		t.Fatalf("issuing again = %v, %v; want the same invoice", again.ID, err)
	}
	if got := balance(t, client, f.student.ID); got != 150000 {
		t.Fatalf("balance after a repeat = %d, want 150000", got)
	}

	international, _ := staffWith(t, client, "student", models.ScopeSelf, nil)
	if _, err := ledger.Issue(ctx, international, f.structure, f.programme.ID, 200, models.CategoryInternational, nil); err != nil {
		t.Fatal(err)
	}
	if got := balance(t, client, international.ID); got != 425000 {
		t.Fatalf("international balance = %d, want 425000", got)
	}
}

func TestOnlyAnApprovedStructureCoveringTheLevelInvoices(t *testing.T) {
	client := tests.New(t)
	f := approvedFees(t, client)
	ctx := client.Context()

	if _, err := ledger.Issue(ctx, f.student, f.structure, f.programme.ID, 300, models.CategoryNational, nil); !errors.Is(err, ledger.ErrNotCovered) {
		t.Fatalf("uncovered level: err = %v, want ErrNotCovered", err)
	}
	if err := model.Update(ctx, &f.structure, db.Values{"status": models.FeeStructureSubmitted}); err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.Issue(ctx, f.student, f.structure, f.programme.ID, 200, models.CategoryNational, nil); !errors.Is(err, ledger.ErrNotApproved) {
		t.Fatalf("pending structure: err = %v, want ErrNotApproved", err)
	}
	client.AssertDatabaseMissing("invoices", db.Values{"user_id": f.student.ID})
}

func TestAnUnpaidInstalmentPastItsDateIsDueNow(t *testing.T) {
	client := tests.New(t)
	f := approvedFees(t, client)
	if _, err := ledger.Issue(client.Context(), f.student, f.structure, f.programme.ID, 200, models.CategoryNational, nil); err != nil {
		t.Fatal(err)
	}

	s := statement(t, client, f)
	if len(s.Rows) != 2 || s.Rows[0].State != ledger.RowOverdue || s.Rows[1].State != ledger.RowUpcoming {
		t.Fatalf("rows = %+v, want overdue then upcoming", s.Rows)
	}
	if s.DueNow != 90000 || s.Left != 150000 {
		t.Fatalf("due now %d, left %d; want 90000 and 150000", s.DueNow, s.Left)
	}
}

func TestAConfirmedPaymentClearsTheOldestInstalmentOnce(t *testing.T) {
	client := tests.New(t)
	f := approvedFees(t, client)
	ctx := client.Context()
	if _, err := ledger.Issue(ctx, f.student, f.structure, f.programme.ID, 200, models.CategoryNational, nil); err != nil {
		t.Fatal(err)
	}

	reference := "MP261203.1042.A12345"
	payment, err := ledger.Record(ctx, ledger.Receipt{UserID: f.student.ID, Amount: 100000, Channel: models.ChannelMTN, Reference: &reference})
	if err != nil {
		t.Fatal(err)
	}
	if got := balance(t, client, f.student.ID); got != 150000 {
		t.Fatalf("balance while pending = %d, want 150000", got)
	}

	if _, err := ledger.Settle(ctx, payment, models.PaymentSucceeded); err != nil {
		t.Fatal(err)
	}
	retried, err := ledger.Record(ctx, ledger.Receipt{UserID: f.student.ID, Amount: 100000, Channel: models.ChannelMTN, Reference: &reference, Status: models.PaymentSucceeded})
	if err != nil || retried.ID != payment.ID {
		t.Fatalf("retried webhook = %v, %v; want the same payment", retried.ID, err)
	}
	if _, err := ledger.Settle(ctx, payment, models.PaymentSucceeded); err != nil {
		t.Fatal(err)
	}
	other, _ := staffWith(t, client, "student", models.ScopeSelf, nil)
	if _, err := ledger.Record(ctx, ledger.Receipt{UserID: other.ID, Amount: 100000, Channel: models.ChannelMTN, Reference: &reference}); !errors.Is(err, ledger.ErrReference) {
		t.Fatalf("someone else's reference: err = %v, want ErrReference", err)
	}
	if _, err := ledger.Record(ctx, ledger.Receipt{UserID: f.student.ID, Amount: 5000, Channel: models.ChannelMTN, Reference: &reference}); !errors.Is(err, ledger.ErrReference) {
		t.Fatalf("a different amount: err = %v, want ErrReference", err)
	}
	if got := balance(t, client, f.student.ID); got != 50000 {
		t.Fatalf("balance = %d, want 50000 after one 100,000 payment", got)
	}
	if _, err := ledger.Settle(ctx, payment, models.PaymentFailed); !errors.Is(err, ledger.ErrSettled) {
		t.Fatalf("failing a succeeded payment: err = %v, want ErrSettled", err)
	}

	s := statement(t, client, f)
	if s.Rows[0].State != ledger.RowPaid || s.Rows[1].Left != 50000 || s.DueNow != 0 {
		t.Fatalf("rows = %+v, due now %d; want the first paid and 50,000 left on the second", s.Rows, s.DueNow)
	}
	if len(s.Receipts) != 1 || s.Receipts[0].Number == "" {
		t.Fatalf("receipts = %+v, want one numbered receipt", s.Receipts)
	}
}

func TestARefundCannotBeMoreThanTheCreditHeld(t *testing.T) {
	client := tests.New(t)
	f := approvedFees(t, client)
	ctx := client.Context()
	if _, err := ledger.Issue(ctx, f.student, f.structure, f.programme.ID, 200, models.CategoryNational, nil); err != nil {
		t.Fatal(err)
	}
	bursar, _ := staffWith(t, client, "bursar", models.ScopeUniversity, nil)
	if _, err := ledger.Record(ctx, ledger.Receipt{UserID: f.student.ID, Amount: 200000, Channel: models.ChannelCash, Status: models.PaymentSucceeded, RecordedBy: &bursar.ID}); err != nil {
		t.Fatal(err)
	}

	if err := ledger.Refund(ctx, f.student.ID, 60000, "Overpaid at the desk", bursar.ID); !errors.Is(err, ledger.ErrRefundTooHigh) {
		t.Fatalf("refund above credit: err = %v, want ErrRefundTooHigh", err)
	}
	if err := ledger.Refund(ctx, f.student.ID, 50000, "Overpaid at the desk", bursar.ID); err != nil {
		t.Fatal(err)
	}
	if got := balance(t, client, f.student.ID); got != 0 {
		t.Fatalf("balance = %d, want 0", got)
	}
}

func TestStudentsSeeTheirOwnFeeStatement(t *testing.T) {
	client := tests.New(t)
	f := approvedFees(t, client)
	if _, err := ledger.Issue(client.Context(), f.student, f.structure, f.programme.ID, 200, models.CategoryNational, nil); err != nil {
		t.Fatal(err)
	}

	page := client.ActingAs(&f.student).Get("/student/fees").AssertInertia("Student/Fees")
	if due := page.Prop[map[string]any]("statement")["due_now"]; due != float64(90000) {
		t.Errorf("due_now = %v, want 90000", due)
	}

	other, _ := staffWith(t, client, "student", models.ScopeSelf, nil)
	page = client.ActingAs(&other).Get("/student/fees").AssertInertia("Student/Fees")
	if left := page.Prop[map[string]any]("statement")["left"]; left != float64(0) {
		t.Errorf("another student's left = %v, want 0", left)
	}
}
