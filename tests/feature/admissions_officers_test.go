package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/notificationtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// choosing adds an application under review with every document verified,
// choosing the programmes given in order.
func choosing(t *testing.T, client *laraveltest.Client, f applicationFixture, programmes ...models.Programme) models.Application {
	t.Helper()

	applicant := client.Create(factories.User)
	submittedAt := time.Now()
	application := models.Application{
		AdmissionIntakeID: f.intake.ID, UserID: applicant.ID, Status: models.ApplicationInVetting, SubmittedAt: &submittedAt,
	}
	if err := model.Create(client.Context(), &application); err != nil {
		t.Fatal(err)
	}
	for i, programme := range programmes {
		if err := model.Create(client.Context(), &models.ApplicationChoice{ApplicationID: application.ID, Rank: int16(i + 1), ProgrammeID: programme.ID}); err != nil {
			t.Fatal(err)
		}
	}

	return application
}

func TestAFacultysAdmissionsOfficerWorksOnlyItsOwnApplications(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	f := takingApplications(t, client, 0)
	ours, theirs := f.onFile[0], f.onFile[1]
	faculty, otherFaculty := facultyOf(t, client, ours), facultyOf(t, client, theirs)
	officer, _ := staffWith(t, client, "admissions_officer", models.ScopeFaculty, &faculty)
	outsider, _ := staffWith(t, client, "admissions_officer", models.ScopeFaculty, &otherFaculty)
	mine := choosing(t, client, f, ours)
	split := choosing(t, client, f, theirs, ours)
	elsewhere := choosing(t, client, f, theirs)
	staff := client.ActingAs(&officer)

	queue := staff.Get(reviews+"?intake="+itoa(f.intake.ID)).AssertProp("canManage", true)
	seen := map[int64]bool{}
	for _, row := range queue.Prop[[]map[string]any]("applications.data") {
		seen[int64(row["id"].(float64))] = true
	}
	if !seen[mine.ID] || !seen[split.ID] || seen[elsewhere.ID] {
		t.Fatalf("the officer's queue holds %v, want only applications that chose the faculty's programmes", seen)
	}
	staff.Get("/staff/students/applications/" + itoa(elsewhere.ID)).AssertNotFound()
	client.ActingAs(&outsider).Get("/staff/students/applications/" + itoa(mine.ID)).AssertNotFound()

	staff.PostJSON(decisions, decide([]int64{mine.ID}, "shortlisted", nil, f.intake.ID)).AssertValid()
	staff.PostJSON(decisions, decide([]int64{split.ID}, "shortlisted", nil, f.intake.ID)).AssertInvalid("programme_id")
	staff.PostJSON(decisions, decide([]int64{split.ID}, "shortlisted", map[string]any{"programme_id": ours.ID}, f.intake.ID)).AssertValid()
	staff.PostJSON(decisions, decide([]int64{elsewhere.ID}, "not_admitted", map[string]any{"note": "No."}, f.intake.ID)).AssertNotFound()
	client.AssertDatabaseHas("applications", db.Values{"id": split.ID, "decision": "shortlisted", "decision_programme_id": ours.ID, "decided_by_id": officer.ID})
	client.AssertDatabaseHas("applications", db.Values{"id": elsewhere.ID, "decision": nil})

	staff.Get("/staff/students/admissions").AssertProp("canManage", false)
	staff.PostJSON("/staff/students/intakes", map[string]any{"name": "Second intake"}).AssertForbidden()
	staff.PostJSON("/staff/students/intakes/"+itoa(f.intake.ID)+"/closure", nil).AssertForbidden()

	closeIntake(t, client, f.intake)
	faculties := staff.Get(reviews + "?intake=" + itoa(f.intake.ID)).Prop[[]map[string]any]("faculties")
	if len(faculties) != 1 || int64(faculties[0]["faculty_id"].(float64)) != faculty {
		t.Fatalf("the officer can send %v, want only their own faculty's list", faculties)
	}
	staff.PostJSON(lists, map[string]any{"intake": f.intake.ID, "faculty_id": otherFaculty}).AssertNotFound()
	staff.PostJSON(lists, map[string]any{"intake": f.intake.ID, "faculty_id": faculty}).AssertValid()
	client.AssertDatabaseHas("admission_lists", db.Values{"faculty_id": faculty, "sent_by_id": officer.ID})
}

func TestAnAdmissionsOfficerAnswersTheirFacultysRequests(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	notificationtest.New(client)
	f := admitted(t, client, 0)
	faculty := facultyOf(t, client, f.programme)
	officer, _ := staffWith(t, client, "admissions_officer", models.ScopeFaculty, &faculty)
	other := client.Create(factories.Faculty)
	outsider, _ := staffWith(t, client, "admissions_officer", models.ScopeFaculty, &other.ID)
	client.ActingAs(&f.applicant).Upload("/apply/requests", map[string][]string{
		"application": {itoa(f.application.ID)}, "kind": {"correction"}, "field": {"name"}, "requested_value": {f.applicant.Name + " Bih"},
	}, scan("birth.pdf")).AssertRedirectContains("/apply/requests/")
	request := requestOf(t, client, f.applicant.ID)
	page := helpInbox + "/" + itoa(request.ID)

	client.ActingAs(&outsider).Get(page).AssertNotFound()
	staff := client.ActingAs(&officer)
	staff.Get(page).AssertProp("canManage", true).AssertProp("correction.approvers.0", f.registrar.Name)
	staff.PostJSON(page+"/answers", map[string]any{"body": "We're checking your birth certificate."}).AssertValid()
	staff.PostJSON(page+"/corrections", map[string]any{"checked": true, "record_note": "Birth certificate reads Bih."}).AssertRedirect(page)
	staff.PostJSON(page+"/correction-approvals", nil).AssertNotFound()

	client.ActingAs(&f.registrar).PostJSON(page+"/correction-approvals", nil).AssertRedirect(page)
	client.AssertDatabaseHas("users", db.Values{"id": f.applicant.ID, "name": f.applicant.Name + " Bih"})
	client.AssertDatabaseHas("help_requests", db.Values{"id": request.ID, "status": "resolved", "checked_by_id": officer.ID})
}
