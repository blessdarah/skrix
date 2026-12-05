package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/notificationtest"
	"go.laravel.com/sms"

	"app/admissions"
	"app/models"
	"app/tests"
)

type waiter struct {
	user        models.User
	application models.Application
}

// waitlisted puts n more applicants on the offer's programme's waiting list,
// in order, and leaves the programme with one place, which the admitted
// applicant's offer takes.
func waitlisted(t *testing.T, client *laraveltest.Client, f offerFixture, n int) []waiter {
	t.Helper()

	if _, err := model.Query[models.IntakeProgramme]().WhereEq("admission_intake_id", f.intake.ID).
		WhereEq("programme_id", f.programme.ID).Update(client.Context(), db.Values{"places": 1}); err != nil {
		t.Fatal(err)
	}
	waiters := make([]waiter, n)
	for i := range waiters {
		user, _ := staffWith(t, client, "applicant", models.ScopeSelf, nil)
		if err := model.Update(client.Context(), &user, db.Values{"phone": "+23767700000" + itoa(int64(i))}); err != nil {
			t.Fatal(err)
		}
		decided := time.Now().Add(time.Duration(i-n) * time.Minute)
		number := "APP-W-" + itoa(int64(i+1))
		application := models.Application{
			AdmissionIntakeID: f.intake.ID, UserID: user.ID, Number: &number, Status: models.ApplicationWaitlisted,
			AdmissionListID: f.application.AdmissionListID,
		}
		if err := model.Create(client.Context(), &application); err != nil {
			t.Fatal(err)
		}
		if err := model.Update(client.Context(), &application, db.Values{
			"decision": models.DecisionWaitlisted, "decision_programme_id": f.programme.ID, "decided_at": decided, "submitted_at": decided,
		}); err != nil {
			t.Fatal(err)
		}
		waiters[i] = waiter{user: user, application: application}
	}

	return waiters
}

func TestOpenPlacesGoToTheWaitingListInOrderFor72Hours(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)
	f := admitted(t, client, 50000)
	f.application, _ = model.Find[models.Application](client.Context(), f.application.ID)
	waiters := waitlisted(t, client, f, 3)
	programme := offerBoard + "/" + itoa(f.programme.ID)
	send := programme + "/waitlist-offers"
	staff := client.ActingAs(&f.registrar)
	list := programme + "?intake=" + itoa(f.intake.ID) + "&tab=waitlist"

	staff.Get(list).AssertProp("sendable", 0).AssertProp("counts.waitlist", 3).
		AssertProp("rows.data.0.rank", 1).AssertProp("rows.data.0.application_id", waiters[0].application.ID)
	staff.PostJSON(send, map[string]any{"intake": f.intake.ID, "count": 1}).AssertInvalid("count")

	client.ActingAs(&f.applicant).PostJSON(f.offer+"/decline", nil).AssertRedirect(f.offer)
	staff.Get(list).AssertProp("sendable", 1).AssertProp("next.0.application_id", waiters[0].application.ID)
	staff.PostJSON(send, map[string]any{"intake": f.intake.ID, "count": 2}).AssertInvalid("count")
	client.ActingAs(&f.dean).PostJSON(send, map[string]any{"intake": f.intake.ID, "count": 1}).AssertForbidden()
	staff.PostJSON(send, map[string]any{"intake": f.intake.ID, "count": 1}).AssertValid()

	offer := offerOf(t, client, waiters[0].application.ID)
	if want := date.Now(client.Context()).Add(72 * time.Hour); offer.Kind != models.OfferWaitlist || offer.Status != models.OfferPending ||
		offer.ExpiresAt.Sub(want).Abs() > time.Minute {
		t.Fatalf("offer = %+v, want a waitlist place open for 72 hours", offer)
	}
	client.AssertDatabaseHas("audit_events", db.Values{"action": "offer.waitlist_offered", "actor_id": f.registrar.ID, "subject_id": offer.ID})
	sent.AssertSentTo(&waiters[0].user, func(s notificationtest.Sent[admissions.WaitlistNotice]) bool {
		text, texted := s.Message[sms.Text]()
		return s.Mail != nil && texted && strings.Contains(text.Body, "/apply/applications/"+itoa(waiters[0].application.ID)+"/offer")
	})
	sent.AssertSentTimes[admissions.WaitlistNotice](1)
	staff.Get(list).AssertProp("sendable", 0).AssertProp("rows.data.0.offer", "pending")
	staff.PostJSON(send, map[string]any{"intake": f.intake.ID, "count": 1}).AssertInvalid("count")

	first := client.ActingAs(&waiters[0].user)
	path := "/apply/applications/" + itoa(waiters[0].application.ID)
	first.Get(path+"/decision").AssertProp("outcome.status", "waitlisted").AssertProp("outcome.offer.kind", "waitlist")
	first.PostJSON(path+"/withdrawal", map[string]any{"reason": "Changed my mind"}).AssertForbidden()
	first.PostJSON(path+"/offer/payment", momoFee()).AssertRedirect(path + "/offer")
	client.Travel(9 * time.Second)
	first.Get(path+"/offer").AssertProp("outcome.offer.status", "accepted")

	if got, _ := model.Find[models.Application](client.Context(), waiters[0].application.ID); got.Status != models.ApplicationAdmitted {
		t.Fatalf("application = %s, want admitted once the waitlist place is paid", got.Status)
	}
	staff.Get(list).AssertProp("counts.waitlist", 3).AssertProp("rows.data.0.rank", 1).AssertProp("rows.data.0.offer", "accepted").
		AssertProp("rows.data.1.offer", nil)
}

func TestAnUnansweredWaitlistOfferLapsesAndThePlaceMovesOn(t *testing.T) {
	client := tests.New(t)
	notificationtest.New(client)
	f := admitted(t, client, 0)
	f.application, _ = model.Find[models.Application](client.Context(), f.application.ID)
	waiters := waitlisted(t, client, f, 2)
	send := offerBoard + "/" + itoa(f.programme.ID) + "/waitlist-offers"
	staff := client.ActingAs(&f.registrar)

	client.ActingAs(&f.applicant).PostJSON(f.offer+"/decline", nil).AssertRedirect(f.offer)
	staff.PostJSON(send, map[string]any{"intake": f.intake.ID, "count": 1}).AssertValid()

	client.Travel(72*time.Hour + time.Minute)
	client.Command("offers:lapse").AssertSuccessful()
	lapsed := offerOf(t, client, waiters[0].application.ID)
	if lapsed.Status != models.OfferLapsed {
		t.Fatalf("offer = %+v, want it lapsed after 72 hours", lapsed)
	}
	client.ActingAs(&waiters[0].user).PostJSON("/apply/applications/"+itoa(waiters[0].application.ID)+"/offer/acceptance", nil).AssertForbidden()
	staff.PostJSON(send, map[string]any{"intake": f.intake.ID, "count": 1}).AssertInvalid("count")

	staff.PostJSON(offerBoard+"/releases", map[string]any{"offers": []int64{lapsed.ID}}).AssertValid()
	staff.PostJSON(send, map[string]any{"intake": f.intake.ID, "count": 1}).AssertValid()
	if offer := offerOf(t, client, waiters[1].application.ID); offer.Kind != models.OfferWaitlist || offer.Status != models.OfferPending {
		t.Fatalf("offer = %+v, want the next on the list offered the place", offer)
	}
}
