package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func capped(t *testing.T, client *laraveltest.Client, programme models.Programme, cap int32) {
	t.Helper()

	if err := model.Update(client.Context(), &programme, db.Values{"approved_cap": cap}); err != nil {
		t.Fatal(err)
	}
}

func capRequestFor(t *testing.T, client *laraveltest.Client, programmeID int64) models.CapRequest {
	t.Helper()

	request, err := model.Query[models.CapRequest]().WhereEq("programme_id", programmeID).OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return request
}

func TestPlacesStayWithinTheProgrammesApprovedCap(t *testing.T) {
	client := tests.New(t)
	f := draftIntake(t, client)
	faculty := facultyOf(t, client, f.programme)
	dean, _ := staffWith(t, client, "dean", models.ScopeFaculty, &faculty)
	capped(t, client, f.programme, 120)
	places := func(n int) map[string]any {
		return map[string]any{"programmes": []any{map[string]any{"programme_id": f.programme.ID, "places": n, "route": "on_file"}}}
	}
	registrar := client.ActingAs(&f.registrar)

	registrar.PutJSON(f.path+"/programmes", places(140)).
		AssertInvalidMessage("programmes.0.places", "140 is above the approved cap of 120. Lower it, or ask "+dean.Name+" (Dean "+
			freshFaculty(t, client, faculty).Code+") to raise the cap in Programmes.")
	registrar.PutJSON(f.path+"/programmes", places(120)).AssertValid()
	client.AssertDatabaseHas("admission_intake_programmes", db.Values{"admission_intake_id": f.intake.ID, "places": 120})

	// A cap lowered after places were set stops the intake from opening.
	capped(t, client, f.programme, 100)
	want := f.programme.Code + ": 120 places is above the approved cap of 100."
	found := false
	for _, problem := range registrar.Get(f.path).Prop[[]map[string]any]("problems") {
		found = found || problem["message"] == want
	}
	if !found {
		t.Fatalf("want the problems to say %q", want)
	}
}

func TestTheDeanRaisesAProgrammesCapWhenAdmissionsAsks(t *testing.T) {
	client := tests.New(t)
	f := draftIntake(t, client)
	faculty := facultyOf(t, client, f.programme)
	dean, _ := staffWith(t, client, "dean", models.ScopeFaculty, &faculty)
	otherFaculty := int64(999999)
	otherDean, _ := staffWith(t, client, "dean", models.ScopeFaculty, &otherFaculty)
	capped(t, client, f.programme, 120)
	registrar := client.ActingAs(&f.registrar)
	asks := f.path + "/cap-requests"
	ask := func(cap int) map[string]any {
		return map[string]any{"programme_id": f.programme.ID, "requested_cap": cap, "reason": "Two new labs this year."}
	}

	registrar.PostJSON(asks, ask(100)).AssertInvalid("requested_cap")
	registrar.PostJSON(asks, ask(140)).AssertRedirect(f.path)
	registrar.PostJSON(asks, ask(160)).AssertForbidden()
	request := capRequestFor(t, client, f.programme.ID)
	if request.Status != models.CapRequestPending || request.ApprovalRequestID == nil || *request.CurrentCap != 120 {
		t.Fatalf("want a pending request from 120 waiting on an approval, got %+v", request)
	}
	registrar.Get(f.path).AssertProp("capAsks."+itoa(f.programme.ID)+".status", "pending")
	client.AssertDatabaseHas("approval_requests", db.Values{"id": *request.ApprovalRequestID, "waiting_role_key": "dean", "waiting_scope_id": faculty})

	inbox := "/staff/inbox/" + itoa(*request.ApprovalRequestID)
	client.ActingAs(&otherDean).PostJSON(inbox+"/approval", nil).AssertNotFound()
	client.ActingAs(&dean).PostJSON(inbox+"/approval", nil).AssertRedirect("/staff/inbox")
	client.AssertDatabaseHas("programmes", db.Values{"id": f.programme.ID, "approved_cap": 140})
	client.AssertDatabaseHas("programme_cap_requests", db.Values{"id": request.ID, "status": "approved"})
	client.AssertDatabaseHas("audit_events", db.Values{"action": "programme.cap_raised", "actor_id": dean.ID, "subject_id": f.programme.ID})

	registrar.PutJSON(f.path+"/programmes", map[string]any{"programmes": []any{
		map[string]any{"programme_id": f.programme.ID, "places": 140, "route": "on_file"},
	}}).AssertValid()
}

func TestADeanSendsBackACapRequestAndTheCapStays(t *testing.T) {
	client := tests.New(t)
	f := draftIntake(t, client)
	faculty := facultyOf(t, client, f.programme)
	dean, _ := staffWith(t, client, "dean", models.ScopeFaculty, &faculty)
	officer, _ := staffWith(t, client, "admissions_officer", models.ScopeFaculty, &faculty)
	capped(t, client, f.programme, 120)
	asks := f.path + "/cap-requests"

	client.ActingAs(&officer).PostJSON(asks, map[string]any{"programme_id": f.programme.ID, "requested_cap": 200}).AssertForbidden()
	client.ActingAs(&f.registrar).PostJSON(asks, map[string]any{"programme_id": f.programme.ID, "requested_cap": 200}).AssertRedirect(f.path)
	request := capRequestFor(t, client, f.programme.ID)

	client.ActingAs(&dean).PostJSON("/staff/inbox/"+itoa(*request.ApprovalRequestID)+"/return", map[string]any{"comment": "The labs only seat 150."}).
		AssertRedirect("/staff/inbox")
	client.AssertDatabaseHas("programmes", db.Values{"id": f.programme.ID, "approved_cap": 120})
	client.AssertDatabaseHas("programme_cap_requests", db.Values{"id": request.ID, "status": "returned"})
	client.ActingAs(&f.registrar).Get(f.path).
		AssertProp("capAsks."+itoa(f.programme.ID)+".status", "returned").
		AssertProp("capAsks."+itoa(f.programme.ID)+".comment", "The labs only seat 150.")

	// Sent back, it can be asked again.
	client.ActingAs(&f.registrar).PostJSON(asks, map[string]any{"programme_id": f.programme.ID, "requested_cap": 150}).AssertRedirect(f.path)
}

func freshFaculty(t *testing.T, client *laraveltest.Client, id int64) models.Faculty {
	t.Helper()

	faculty, err := model.Find[models.Faculty](client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	return faculty
}
