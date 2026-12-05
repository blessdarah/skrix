package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/notificationtest"
	"go.laravel.com/webtest"

	"app/admissions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

const offerBoard = "/staff/students/offers"

// standingOn reads one programme's standing from the Offers board.
func standingOn(t *testing.T, res *webtest.Response, programmeID int64) admissions.Standing {
	t.Helper()

	res.AssertInertia("Students/Offers")
	for _, s := range res.Prop[[]admissions.Standing]("programmes") {
		if s.ProgrammeID == programmeID {
			return s
		}
	}
	t.Fatalf("programme %d isn't on the board", programmeID)

	return admissions.Standing{}
}

func assertStanding(t *testing.T, got admissions.Standing, pending, declined, held, open int) {
	t.Helper()

	if got.Places != 40 || got.Pending != pending || got.Declined != declined || got.Held != held || got.Open != open {
		t.Fatalf("standing = %+v, want %d pending, %d declined, %d held, %d open of 40", got, pending, declined, held, open)
	}
}

func TestAdmissionsFollowsHowEachProgrammeTakesUpItsPlaces(t *testing.T) {
	client := tests.New(t)
	notificationtest.New(client)
	f := admitted(t, client, 50000)
	board := offerBoard + "?intake=" + itoa(f.intake.ID)
	programme := offerBoard + "/" + itoa(f.programme.ID) + "?intake=" + itoa(f.intake.ID)
	staff := client.ActingAs(&f.registrar)

	assertStanding(t, standingOn(t, staff.Get(board), f.programme.ID), 1, 0, 0, 39)
	staff.Get(programme).AssertInertia("Students/ProgrammeOffers").
		AssertProp("filter.tab", "pending").AssertProp("rows.data.0.id", offerOf(t, client, f.application.ID).ID).
		AssertProp("counts.pending", 1)

	client.ActingAs(&f.applicant).PostJSON(f.offer+"/decline", map[string]any{"reason": "Studying abroad"}).AssertRedirect(f.offer)
	assertStanding(t, standingOn(t, staff.Get(board), f.programme.ID), 0, 1, 0, 40)
	offer := offerOf(t, client, f.application.ID)
	staff.Get(programme+"&tab=declined&offer="+itoa(offer.ID)).
		AssertProp("rows.data.0.decline_reason", "Studying abroad").
		AssertProp("offer.id", offer.ID).AssertProp("offer.trail.0.action", "offer.declined")
	staff.Get(programme+"&tab=declined&q=nobody").AssertProp("rows.total", 0)

	assertStanding(t, standingOn(t, client.ActingAs(&f.dean).Get(board), f.programme.ID), 0, 1, 0, 40)
	faculty := client.Create(factories.Faculty)
	otherDean, _ := staffWith(t, client, "dean", models.ScopeFaculty, &faculty.ID)
	client.ActingAs(&otherDean).Get(board).AssertProp("programmes", []any{})
	client.ActingAs(&otherDean).Get(programme).AssertNotFound()
	client.ActingAs(&f.applicant).Get(board).AssertForbidden()
}

func TestLapsedOffersHoldTheirPlaceUntilAdmissionsReleasesIt(t *testing.T) {
	client := tests.New(t)
	notificationtest.New(client)
	f := admitted(t, client, 50000)
	board := offerBoard + "?intake=" + itoa(f.intake.ID)
	staff := client.ActingAs(&f.registrar)
	offer := offerOf(t, client, f.application.ID)

	staff.PostJSON(offerBoard+"/releases", map[string]any{"offers": []int64{offer.ID}}).AssertInvalid("offers")

	client.Travel(offer.ExpiresAt.Sub(date.Now(client.Context())) + time.Minute)
	client.Command("offers:lapse").AssertSuccessful()
	assertStanding(t, standingOn(t, staff.Get(board), f.programme.ID), 0, 0, 1, 39)
	staff.Get(offerBoard+"/"+itoa(f.programme.ID)+"?intake="+itoa(f.intake.ID)+"&tab=lapsed").
		AssertProp("rows.data.0.released_at", nil).AssertProp("canManage", true)

	client.ActingAs(&f.dean).PostJSON(offerBoard+"/releases", map[string]any{"offers": []int64{offer.ID}}).AssertForbidden()
	staff.PostJSON(offerBoard+"/releases", map[string]any{"offers": []int64{offer.ID, 999999}}).AssertInvalid("offers")
	staff.PostJSON(offerBoard+"/releases", map[string]any{"offers": []int64{offer.ID}}).AssertRedirectContains(offerBoard)

	if offer := offerOf(t, client, f.application.ID); offer.ReleasedAt == nil || offer.ReleasedByID == nil || *offer.ReleasedByID != f.registrar.ID {
		t.Fatalf("offer = %+v, want it released by the registrar", offer)
	}
	client.AssertDatabaseHas("audit_events", db.Values{"action": "offer.released", "actor_id": f.registrar.ID, "subject_id": offer.ID})
	assertStanding(t, standingOn(t, staff.Get(board), f.programme.ID), 0, 0, 0, 40)
	staff.PostJSON(offerBoard+"/releases", map[string]any{"offers": []int64{offer.ID}}).AssertInvalid("offers")
}
