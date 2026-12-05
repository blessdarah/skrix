package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/notificationtest"

	"app/models"
	"app/tests"
)

type offerFixture struct {
	applicationFixture
	application models.Application
	offer       string
	programme   models.Programme
	registrar   models.User
	dean        models.User
}

// admitted takes an application through the review queue and the Dean's
// approval, so its applicant holds an offer with the given acceptance fee
// that must be taken up within a week. The client must fake notifications.
func admitted(t *testing.T, client *laraveltest.Client, fee int64) offerFixture {
	t.Helper()

	f := takingApplications(t, client, 0)
	programme := f.onFile[0]
	faculty := facultyOf(t, client, programme)
	registrar, _ := staffWith(t, client, "registrar", models.ScopeUniversity, nil)
	dean, _ := staffWith(t, client, "dean", models.ScopeFaculty, &faculty)

	application, err := model.Query[models.Application]().WhereEq("user_id", f.applicant.ID).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &application, db.Values{"status": models.ApplicationInVetting, "submitted_at": time.Now()}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.ApplicationChoice{ApplicationID: application.ID, Rank: 1, ProgrammeID: programme.ID}); err != nil {
		t.Fatal(err)
	}
	acceptBy := date.Today(client.Context()).AddDays(7)
	if _, err := model.Query[models.AdmissionIntake]().WhereEq("id", f.intake.ID).
		Update(client.Context(), db.Values{"accept_by": acceptBy, "acceptance_fee": fee}); err != nil {
		t.Fatal(err)
	}

	staff := client.ActingAs(&registrar)
	staff.PostJSON(decisions, decide([]int64{application.ID}, "shortlisted", nil, f.intake.ID)).AssertValid()
	closeIntake(t, client, f.intake)
	client.ActingAs(&f.applicant).Get(f.path + "/offer").AssertNotFound()
	staff.PostJSON(lists, map[string]any{"intake": f.intake.ID, "faculty_id": faculty}).AssertValid()
	list, err := model.Query[models.AdmissionList]().WhereEq("faculty_id", faculty).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := lists + "/" + itoa(list.ID)
	client.ActingAs(&dean).PostJSON(path+"/approval", nil).AssertRedirect(path)

	return offerFixture{
		applicationFixture: f, application: application, offer: f.path + "/offer",
		programme: programme, registrar: registrar, dean: dean,
	}
}

func offerOf(t *testing.T, client *laraveltest.Client, applicationID int64) models.Offer {
	t.Helper()

	offer, err := model.Query[models.Offer]().WhereEq("application_id", applicationID).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return offer
}

func TestAdmittedApplicantsAcceptTheirOfferByPayingTheAcceptanceFee(t *testing.T) {
	client := tests.New(t)
	notificationtest.New(client)
	f := admitted(t, client, 50000)
	as := client.ActingAs(&f.applicant)

	offer := offerOf(t, client, f.application.ID)
	deadline := date.Today(client.Context()).AddDays(8).In(date.Now(client.Context()).Location()).Add(-time.Second)
	if offer.Status != models.OfferPending || offer.Kind != models.OfferPlace || !offer.ExpiresAt.Equal(deadline) {
		t.Fatalf("offer = %+v, want a pending place open until %s", offer, deadline)
	}
	as.Get(f.offer).AssertInertia("Apply/Offer").AssertProp("outcome.offer.status", "pending")
	as.Get(f.path+"/decision").AssertProp("outcome.offer.status", "pending")
	other, _ := staffWith(t, client, "applicant", models.ScopeSelf, nil)
	client.ActingAs(&other).Get(f.offer).AssertNotFound()
	client.ActingAs(&other).PostJSON(f.offer+"/payment", momoFee()).AssertNotFound()

	as.PostJSON(f.offer+"/acceptance", nil).AssertForbidden()
	as.PostJSON(f.offer+"/payment", map[string]any{"channel": "bank", "phone": "677123456"}).AssertInvalid("channel")
	as.PostJSON(f.offer+"/payment", map[string]any{"channel": "mtn_momo", "phone": "12"}).AssertInvalid("phone")
	as.PostJSON(f.offer+"/payment", momoFee()).AssertRedirect(f.offer)

	payment := latestPayment(t, client, f.applicant.ID)
	if offer := offerOf(t, client, f.application.ID); offer.PaymentID == nil || *offer.PaymentID != payment.ID ||
		payment.Amount != 50000 || offer.Status != models.OfferPending {
		t.Fatalf("offer %+v, payment %+v: want a pending 50,000 XAF acceptance fee", offer, payment)
	}
	if got := balance(t, client, f.applicant.ID); got != 0 {
		t.Fatalf("balance = %d, want nothing charged before the payer approves", got)
	}
	as.PostJSON(f.offer+"/payment", momoFee()).AssertForbidden()
	as.PostJSON(f.offer+"/decline", nil).AssertForbidden()

	client.Travel(9 * time.Second)
	as.Get(f.offer).AssertProp("outcome.offer.status", "accepted").AssertProp("outcome.offer.payment.status", "succeeded")
	if got := balance(t, client, f.applicant.ID); got != 0 {
		t.Fatalf("balance = %d, want the fee charged and paid", got)
	}
	client.AssertDatabaseHas("ledger_entries", db.Values{"user_id": f.applicant.ID, "kind": "charge", "amount": 50000})
	client.AssertDatabaseHas("audit_events", db.Values{"action": "offer.fee_requested", "actor_id": f.applicant.ID})
	client.AssertDatabaseHas("audit_events", db.Values{"action": "offer.accepted"})
	as.PostJSON(f.offer+"/payment", momoFee()).AssertForbidden()
	as.PostJSON(f.offer+"/decline", nil).AssertForbidden()
}

func TestAnOfferWithoutAnAcceptanceFeeIsAcceptedStraightAway(t *testing.T) {
	client := tests.New(t)
	notificationtest.New(client)
	f := admitted(t, client, 0)

	client.ActingAs(&f.applicant).PostJSON(f.offer+"/acceptance", nil).AssertRedirect(f.offer)
	client.ActingAs(&f.applicant).PostJSON(f.offer+"/acceptance", nil).AssertForbidden()
	if offer := offerOf(t, client, f.application.ID); offer.Status != models.OfferAccepted || offer.PaymentID != nil {
		t.Fatalf("offer = %+v, want it accepted with no payment", offer)
	}
}

func TestAnApplicantCanCancelTheAcceptancePromptAndDeclineTheirPlace(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"PAYMENTS_FAKE_DELAY_SECONDS": "600"}))
	notificationtest.New(client)
	f := admitted(t, client, 50000)
	as := client.ActingAs(&f.applicant)

	as.PostJSON(f.offer+"/payment", momoFee()).AssertRedirect(f.offer)
	as.DeleteJSON(f.offer+"/payment", nil).AssertRedirect(f.offer)
	as.DeleteJSON(f.offer+"/payment", nil).AssertInvalid("payment")

	long := make([]byte, 301)
	for i := range long {
		long[i] = 'a'
	}
	as.PostJSON(f.offer+"/decline", map[string]any{"reason": string(long)}).AssertInvalid("reason")
	as.PostJSON(f.offer+"/decline", map[string]any{"reason": " Going to another university "}).AssertRedirect(f.offer)

	offer := offerOf(t, client, f.application.ID)
	if offer.Status != models.OfferDeclined || offer.DeclinedAt == nil || offer.DeclineReason == nil || *offer.DeclineReason != "Going to another university" {
		t.Fatalf("offer = %+v, want it declined with the reason", offer)
	}
	client.AssertDatabaseHas("audit_events", db.Values{"action": "offer.declined", "actor_id": f.applicant.ID})
	as.Get(f.offer).AssertProp("outcome.offer.status", "declined")
	as.PostJSON(f.offer+"/payment", momoFee()).AssertForbidden()
	as.PostJSON(f.offer+"/decline", nil).AssertForbidden()
}

func TestUnpaidOffersLapseAfterTheDeadlineButAPaymentInFlightStillCounts(t *testing.T) {
	client := tests.New(t)
	notificationtest.New(client)
	unpaid := admitted(t, client, 50000)
	paying := admitted(t, client, 50000)

	client.Command("offers:lapse").AssertSuccessful()
	if offer := offerOf(t, client, unpaid.application.ID); offer.Status != models.OfferPending {
		t.Fatalf("offer = %+v, want it still open before the deadline", offer)
	}

	expires := offerOf(t, client, paying.application.ID).ExpiresAt
	client.Travel(expires.Sub(date.Now(client.Context())) - 3*time.Second)
	client.ActingAs(&paying.applicant).PostJSON(paying.offer+"/payment", momoFee()).AssertRedirect(paying.offer)
	client.Travel(5 * time.Second)
	client.Command("offers:lapse").AssertSuccessful()

	if offer := offerOf(t, client, unpaid.application.ID); offer.Status != models.OfferLapsed || offer.LapsedAt == nil {
		t.Fatalf("offer = %+v, want it lapsed past the deadline", offer)
	}
	if offer := offerOf(t, client, paying.application.ID); offer.Status != models.OfferPending {
		t.Fatalf("offer = %+v, want it held while the payment waits", offer)
	}
	client.AssertDatabaseHas("audit_events", db.Values{"action": "offer.lapsed"})
	client.ActingAs(&unpaid.applicant).PostJSON(unpaid.offer+"/payment", momoFee()).AssertForbidden()
	client.ActingAs(&unpaid.applicant).Get(unpaid.offer).AssertProp("outcome.offer.status", "lapsed")

	client.Travel(5 * time.Second)
	client.Command("payments:check").AssertSuccessful()
	client.Command("offers:lapse").AssertSuccessful()
	if offer := offerOf(t, client, paying.application.ID); offer.Status != models.OfferAccepted {
		t.Fatalf("offer = %+v, want it accepted: the fee was paid in time", offer)
	}
}
