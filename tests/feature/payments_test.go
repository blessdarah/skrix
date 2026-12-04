package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/holds"
	"app/models"
	"app/tests"
)

// heldStudent owes 90,000 overdue of a 150,000 year, and is on a
// registration hold for it.
func heldStudent(t *testing.T, client *laraveltest.Client) ledgerFixture {
	t.Helper()

	f := invoicedWithGrace(t, client, 0)
	if err := holds.Review(client.Context(), f.student.ID); err != nil {
		t.Fatal(err)
	}

	return f
}

func latestPayment(t *testing.T, client *laraveltest.Client, userID int64) models.Payment {
	t.Helper()

	payment, err := model.Query[models.Payment]().WhereEq("user_id", userID).OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return payment
}

func momo(amount int64) map[string]any {
	return map[string]any{"channel": "mtn_momo", "phone": "+237 6 77 41 22 90", "amount": amount, "purpose": "First instalment"}
}

func TestAMobileMoneyPaymentSettlesOnceTheProviderConfirmsIt(t *testing.T) {
	client := tests.New(t)
	f := heldStudent(t, client)
	student := client.ActingAs(&f.student)

	student.Get("/student/fees/pay").AssertInertia("Student/Pay").AssertProp("minimum", float64(5000))
	student.PostJSON("/student/fees/payments", momo(1000)).AssertInvalid("amount")
	student.PostJSON("/student/fees/payments", momo(150001)).AssertInvalid("amount")
	student.PostJSON("/student/fees/payments", map[string]any{"channel": "bank", "phone": "677412290", "amount": 90000}).AssertInvalid("channel")
	student.PostJSON("/student/fees/payments", map[string]any{"channel": "mtn_momo", "phone": "1234", "amount": 90000}).AssertInvalid("phone")

	student.PostJSON("/student/fees/payments", momo(90000)).AssertValid()
	payment := latestPayment(t, client, f.student.ID)
	if payment.Status != models.PaymentPending || payment.Reference == nil || *payment.Reference == "" || *payment.Phone != "+237677412290" {
		t.Fatalf("payment = %+v, want pending with the provider's reference", payment)
	}
	page := "/student/fees?payment=" + itoa(payment.ID)
	if got := student.Get(page).Prop[map[string]any]("payment")["status"]; got != "pending" {
		t.Fatalf("status = %v before the payer approves, want pending", got)
	}
	if got := balance(t, client, f.student.ID); got != 150000 {
		t.Fatalf("balance = %d while pending, want 150000", got)
	}

	client.Travel(9 * time.Second)
	if got := student.Get(page).Prop[map[string]any]("payment")["status"]; got != "succeeded" {
		t.Fatalf("status = %v once confirmed, want succeeded", got)
	}
	if got := balance(t, client, f.student.ID); got != 60000 {
		t.Fatalf("balance = %d, want 60000", got)
	}
	if onHold(t, client, f.student.ID, models.HoldRegistration) {
		t.Fatal("still on hold after paying the overdue instalment")
	}

	other, _ := staffWith(t, client, "student", models.ScopeSelf, nil)
	if got := client.ActingAs(&other).Get(page).Prop[any]("payment"); got != nil {
		t.Fatalf("someone else following the payment sees %v, want nothing", got)
	}
}

func TestAPaymentCanBeCancelledOrExpiresUnanswered(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"PAYMENTS_FAKE_DELAY_SECONDS": "600"}))
	f := heldStudent(t, client)
	student := client.ActingAs(&f.student)

	student.PostJSON("/student/fees/payments", momo(90000)).AssertValid()
	cancelled := latestPayment(t, client, f.student.ID)
	student.DeleteJSON("/student/fees/payments/"+itoa(cancelled.ID), nil).AssertValid()
	client.AssertDatabaseHas("payments", db.Values{"id": cancelled.ID, "status": "failed", "failure_reason": "You cancelled this payment."})
	student.DeleteJSON("/student/fees/payments/"+itoa(cancelled.ID), nil).AssertInvalid("payment")

	student.PostJSON("/student/fees/payments", momo(90000)).AssertValid()
	unanswered := latestPayment(t, client, f.student.ID)
	client.Travel(4 * time.Minute)
	client.Command("payments:check").AssertSuccessful()
	client.AssertDatabaseHas("payments", db.Values{"id": unanswered.ID, "status": "pending"})

	client.Travel(2 * time.Minute)
	client.Command("payments:check").AssertSuccessful()
	client.AssertDatabaseHas("payments", db.Values{"id": unanswered.ID, "status": "expired"})
	if got := balance(t, client, f.student.ID); got != 150000 {
		t.Fatalf("balance = %d, want 150000 with nothing paid", got)
	}
}

func TestTheScheduledCheckSettlesPaymentsThePayerLeft(t *testing.T) {
	client := tests.New(t)
	f := heldStudent(t, client)

	client.ActingAs(&f.student).PostJSON("/student/fees/payments", momo(90000)).AssertValid()
	payment := latestPayment(t, client, f.student.ID)

	client.Travel(9 * time.Second)
	client.Command("payments:check").AssertSuccessful()
	client.AssertDatabaseHas("payments", db.Values{"id": payment.ID, "status": "succeeded"})
	if got := balance(t, client, f.student.ID); got != 60000 {
		t.Fatalf("balance = %d, want 60000", got)
	}
}

func sendSlip(client *laraveltest.Client, student models.User, number string, amount string) *webtest.Response {
	fields := url.Values{
		"bank": {"Afriland First Bank"}, "slip_number": {number}, "amount": {amount},
		"paid_on": {date.Today(client.Context()).String()}, "purpose": {"First instalment"},
	}

	return client.ActingAs(&student).Upload("/student/fees/slips", fields,
		webtest.File{Field: "slip", Name: "slip.pdf", Content: []byte("%PDF-1.7 bank slip")})
}

func slipFor(t *testing.T, client *laraveltest.Client, userID int64) models.BankSlip {
	t.Helper()

	slip, err := model.Query[models.BankSlip]().WhereEq("user_id", userID).OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return slip
}

func TestTheBursarConfirmsOrRejectsABankSlip(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	f := heldStudent(t, client)
	bursar, _ := staffWith(t, client, "bursar", models.ScopeUniversity, nil)
	dean, _ := staffWith(t, client, "dean", models.ScopeUniversity, nil)

	client.ActingAs(&f.student).Get("/student/fees/slips/create").AssertInertia("Student/BankSlip")
	sendSlip(client, f.student, "afb-0098  4471 22", "90000").AssertRedirect("/student/fees/slips/" + itoa(slipFor(t, client, f.student.ID).ID))
	first := slipFor(t, client, f.student.ID)
	client.AssertDatabaseHas("bank_slips", db.Values{"id": first.ID, "slip_number": "AFB-0098 4471 22", "status": "pending"})
	client.AssertDatabaseHas("payments", db.Values{"id": first.PaymentID, "channel": "bank", "status": "pending", "amount": 90000})
	if got := balance(t, client, f.student.ID); got != 150000 {
		t.Fatalf("balance = %d before the bursary checks the slip, want 150000", got)
	}
	sendSlip(client, f.student, "AFB-0098 4471 22", "90000").AssertInvalid("slip_number")

	other, _ := staffWith(t, client, "student", models.ScopeSelf, nil)
	client.ActingAs(&other).Get("/student/fees/slips/" + itoa(first.ID)).AssertNotFound()
	client.ActingAs(&f.student).Get("/student/fees/slips/" + itoa(first.ID)).AssertInertia("Student/BankSlipSent")

	queue := client.ActingAs(&bursar).Get("/staff/money/payments").AssertInertia("Money/Payments").AssertProp("canReview", true)
	if got := queue.Prop[[]map[string]any]("slips"); len(got) != 1 || got[0]["url"] == "" {
		t.Fatalf("slips = %v, want the one slip with a link to its file", got)
	}

	decision := "/staff/money/slips/" + itoa(first.ID) + "/decision"
	client.ActingAs(&dean).PostJSON(decision, map[string]any{"decision": "confirm"}).AssertForbidden()
	client.ActingAs(&bursar).PostJSON(decision, map[string]any{"decision": "reject"}).AssertInvalid("reason")
	client.ActingAs(&bursar).PostJSON(decision, map[string]any{"decision": "reject", "reason": "The amount is unreadable"}).AssertValid()
	client.AssertDatabaseHas("bank_slips", db.Values{"id": first.ID, "status": "rejected", "reject_reason": "The amount is unreadable", "reviewed_by_id": bursar.ID})
	client.AssertDatabaseHas("payments", db.Values{"id": first.PaymentID, "status": "failed"})

	sendSlip(client, f.student, "AFB-0098 4471 22", "90000").AssertValid()
	second := slipFor(t, client, f.student.ID)
	confirm := "/staff/money/slips/" + itoa(second.ID) + "/decision"
	client.ActingAs(&bursar).PostJSON(confirm, map[string]any{"decision": "confirm"}).AssertValid()
	client.AssertDatabaseHas("bank_slips", db.Values{"id": second.ID, "status": "confirmed"})
	client.AssertDatabaseHas("audit_events", db.Values{"action": "bank_slip.confirmed", "subject_id": second.ID})
	if got := balance(t, client, f.student.ID); got != 60000 {
		t.Fatalf("balance = %d once confirmed, want 60000", got)
	}
	if onHold(t, client, f.student.ID, models.HoldRegistration) {
		t.Fatal("still on hold after the slip was confirmed")
	}
	client.ActingAs(&bursar).PostJSON(confirm, map[string]any{"decision": "confirm"}).AssertForbidden()
	sendSlip(client, f.student, "AFB-0098 4471 22", "60000").AssertInvalid("slip_number")
}

func TestAStudentWithdrawsASlipStillWaiting(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	f := heldStudent(t, client)

	sendSlip(client, f.student, "UBA 1", "300000").AssertInvalid("amount")
	sendSlip(client, f.student, "UBA 1", "90000").AssertValid()
	slip := slipFor(t, client, f.student.ID)

	other, _ := staffWith(t, client, "student", models.ScopeSelf, nil)
	client.ActingAs(&other).DeleteJSON("/student/fees/slips/"+itoa(slip.ID), nil).AssertNotFound()
	client.ActingAs(&f.student).DeleteJSON("/student/fees/slips/"+itoa(slip.ID), nil).AssertValid()
	client.AssertDatabaseHas("bank_slips", db.Values{"id": slip.ID, "status": "withdrawn", "reviewed_by_id": nil})
	client.AssertDatabaseHas("payments", db.Values{"id": slip.PaymentID, "status": "failed", "failure_reason": "Replaced by the student."})
	sendSlip(client, f.student, "UBA 1", "90000").AssertValid()
}

func TestPaymentsStillWaitingCountTowardsWhatIsLeft(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"), laraveltest.Env(map[string]string{"PAYMENTS_FAKE_DELAY_SECONDS": "600"}))
	f := heldStudent(t, client)
	student := client.ActingAs(&f.student)

	student.PostJSON("/student/fees/payments", momo(90000)).AssertValid()
	sendSlip(client, f.student, "AFB 1", "90000").AssertInvalid("amount")
	sendSlip(client, f.student, "AFB 1", "60000").AssertValid()
	student.PostJSON("/student/fees/payments", momo(5000)).AssertInvalid("amount")

	waiting := latestPayment(t, client, f.student.ID)
	if waiting.Channel != models.ChannelBank {
		t.Fatalf("latest payment = %+v, want the slip with nothing recorded after it", waiting)
	}
	client.ActingAs(&f.student).DeleteJSON("/student/fees/slips/"+itoa(slipFor(t, client, f.student.ID).ID), nil).AssertValid()
	student.PostJSON("/student/fees/payments", momo(60000)).AssertValid()
}

func TestTheFakeGatewayNeverRunsInProduction(t *testing.T) {
	cases := map[string]struct {
		env  map[string]string
		fake bool
	}{
		"production even when asked":   {map[string]string{"APP_ENV": "production", "PAYMENTS_GATEWAY": "fake"}, false},
		"staging by default":           {map[string]string{"APP_ENV": "staging"}, false},
		"staging when asked":           {map[string]string{"APP_ENV": "staging", "PAYMENTS_GATEWAY": "fake"}, true},
		"local development by default": {map[string]string{"APP_ENV": "local"}, true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			c.env["APP_URL"] = "http://example.com"
			client := tests.New(t, laraveltest.Env(c.env))
			f := heldStudent(t, client)

			client.ActingAs(&f.student).PostJSON("/student/fees/payments", momo(90000)).AssertValid()
			payment := latestPayment(t, client, f.student.ID)
			if got := payment.Status == models.PaymentPending && payment.Reference != nil; got != c.fake {
				t.Fatalf("payment = %+v, want the fake to take it: %v", payment, c.fake)
			}
			if !c.fake && (payment.Status != models.PaymentFailed || payment.FailureReason == nil) {
				t.Fatalf("payment = %+v, want it refused with a reason", payment)
			}
		})
	}
}
