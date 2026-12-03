package feature_test

import (
	"errors"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/holds"
	"app/ledger"
	"app/models"
	"app/tests"
)

// invoicedWithGrace invoices the fixture student, whose first instalment of
// 90,000 fell due ten days ago, under a structure with the grace period given.
func invoicedWithGrace(t *testing.T, client *laraveltest.Client, grace int16) ledgerFixture {
	t.Helper()

	f := approvedFees(t, client)
	ctx := client.Context()
	if err := model.Update(ctx, &f.structure, db.Values{"hold_grace_days": grace}); err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.Issue(ctx, f.student, f.structure, f.programme.ID, 200, models.CategoryNational, nil); err != nil {
		t.Fatal(err)
	}

	return f
}

func onHold(t *testing.T, client *laraveltest.Client, userID int64, block models.HoldBlock) bool {
	t.Helper()

	held, err := holds.Has(client.Context(), userID, block)
	if err != nil {
		t.Fatal(err)
	}

	return held
}

func pay(t *testing.T, client *laraveltest.Client, userID, amount int64) {
	t.Helper()

	if _, err := ledger.Record(client.Context(), ledger.Receipt{UserID: userID, Amount: amount, Channel: models.ChannelCash, Status: models.PaymentSucceeded}); err != nil {
		t.Fatal(err)
	}
}

func TestAFeeHoldStartsOnceTheGracePeriodEnds(t *testing.T) {
	client := tests.New(t)
	f := invoicedWithGrace(t, client, 15)

	client.Command("holds:sweep").AssertSuccessful().AssertErrorOutputContains("Reviewed fee holds for 1 people.")
	if onHold(t, client, f.student.ID, models.HoldRegistration) {
		t.Fatal("on hold five days before the grace period ends")
	}

	client.Travel(6 * 24 * time.Hour)
	client.Command("holds:sweep").AssertSuccessful()
	if !onHold(t, client, f.student.ID, models.HoldRegistration) || !onHold(t, client, f.student.ID, models.HoldResults) {
		t.Fatal("not on hold for registration and results once the grace period ended")
	}
	if onHold(t, client, f.student.ID, models.HoldExams) {
		t.Fatal("on hold for exams, which the structure doesn't block")
	}
	client.AssertDatabaseHas("holds", db.Values{"user_id": f.student.ID, "kind": models.HoldFinancial, "reason": "First instalment overdue", "fee_structure_id": f.structure.ID})
	client.AssertDatabaseHas("audit_events", db.Values{"action": "holds.placed", "actor_id": nil})

	client.Command("holds:sweep").AssertSuccessful()
	if n, _ := model.Query[models.Hold]().WhereEq("user_id", f.student.ID).Count(client.Context()); n != 1 {
		t.Fatalf("%d holds after sweeping again, want 1", n)
	}
}

func TestPayingTheOverdueInstalmentLiftsTheHold(t *testing.T) {
	client := tests.New(t)
	f := invoicedWithGrace(t, client, 0)
	if err := holds.Review(client.Context(), f.student.ID); err != nil {
		t.Fatal(err)
	}
	if !onHold(t, client, f.student.ID, models.HoldRegistration) {
		t.Fatal("not on hold with the first instalment overdue")
	}

	pay(t, client, f.student.ID, 86000)
	if onHold(t, client, f.student.ID, models.HoldRegistration) {
		t.Fatal("still on hold owing 4,000, under the 5,000 minimum balance")
	}
	client.AssertDatabaseHas("holds", db.Values{"user_id": f.student.ID, "lift_reason": "Paid", "lifted_by_id": nil})
}

func TestAHoldLiftedByStaffStaysLiftedUntilAnotherInstalmentIsOverdue(t *testing.T) {
	client := tests.New(t)
	f := invoicedWithGrace(t, client, 0)
	ctx := client.Context()
	if err := holds.Review(ctx, f.student.ID); err != nil {
		t.Fatal(err)
	}
	active, err := holds.Active(ctx, f.student.ID)
	if err != nil || len(active) != 1 {
		t.Fatalf("active holds = %v, %v; want one", active, err)
	}
	bursar, _ := staffWith(t, client, "bursar", models.ScopeUniversity, nil)
	if _, err := holds.Lift(ctx, active[0], "Payment plan agreed", bursar); err != nil {
		t.Fatal(err)
	}
	if _, err := holds.Lift(ctx, active[0], "Again", bursar); !errors.Is(err, holds.ErrLifted) {
		t.Fatalf("lifting twice: err = %v, want ErrLifted", err)
	}

	client.Command("holds:sweep").AssertSuccessful()
	if onHold(t, client, f.student.ID, models.HoldRegistration) {
		t.Fatal("the sweep put back a hold the Bursar lifted")
	}

	client.Travel(61 * 24 * time.Hour)
	client.Command("holds:sweep").AssertSuccessful()
	if !onHold(t, client, f.student.ID, models.HoldRegistration) {
		t.Fatal("not on hold once the second instalment was overdue too")
	}
	client.AssertDatabaseHas("holds", db.Values{"user_id": f.student.ID, "reason": "Second instalment overdue", "lifted_at": nil})
}

func TestStaffPlaceAndLiftAnAcademicHold(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	student, _ := staffWith(t, client, "student", models.ScopeSelf, nil)
	registrar, _ := staffWith(t, client, "registrar", models.ScopeUniversity, nil)

	note := "Medical certificate not submitted at matriculation."
	hold, err := holds.Place(ctx, models.Hold{
		UserID: student.ID, Kind: models.HoldAcademic, Reason: "Missing document · medical certificate", Note: &note,
		Blocks: db.NewJSON([]models.HoldBlock{models.HoldRegistration, models.HoldTranscripts}),
	}, registrar)
	if err != nil {
		t.Fatal(err)
	}
	if !onHold(t, client, student.ID, models.HoldTranscripts) || onHold(t, client, student.ID, models.HoldResults) {
		t.Fatal("an academic hold should block exactly what it names")
	}
	if err := holds.Review(ctx, student.ID); err != nil {
		t.Fatal(err)
	}
	if !onHold(t, client, student.ID, models.HoldTranscripts) {
		t.Fatal("reviewing fees lifted an academic hold")
	}

	if _, err := holds.Lift(ctx, hold, "Certificate received", registrar); err != nil {
		t.Fatal(err)
	}
	if onHold(t, client, student.ID, models.HoldTranscripts) {
		t.Fatal("still on hold after it was lifted")
	}
	client.AssertDatabaseHas("audit_events", db.Values{"action": "holds.lifted", "subject_id": hold.ID, "actor_id": registrar.ID})
}

func TestStudentsSeeTheirFeeHoldOnTheirStatement(t *testing.T) {
	client := tests.New(t)
	f := invoicedWithGrace(t, client, 0)
	if err := holds.Review(client.Context(), f.student.ID); err != nil {
		t.Fatal(err)
	}

	page := client.ActingAs(&f.student).Get("/student/fees").AssertInertia("Student/Fees")
	active := page.Prop[[]any]("holds")
	if len(active) != 1 || active[0].(map[string]any)["kind"] != "financial" {
		t.Fatalf("holds = %v, want the fee hold", active)
	}
	if _, ok := active[0].(map[string]any)["note"]; ok {
		t.Error("the staff note reached the student")
	}
}
