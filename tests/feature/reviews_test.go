package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const (
	reviews   = "/staff/students/reviews"
	decisions = "/staff/students/reviews/decisions"
)

// vetted adds another applicant whose application is under review with
// every document verified, choosing the programme given first.
func vetted(t *testing.T, client *laraveltest.Client, f applicationFixture, programme models.Programme) models.Application {
	t.Helper()

	applicant := client.Create(factories.User)
	submittedAt := time.Now()
	application := models.Application{
		AdmissionIntakeID: f.intake.ID, UserID: applicant.ID, Status: models.ApplicationInVetting, SubmittedAt: &submittedAt,
	}
	if err := model.Create(client.Context(), &application); err != nil {
		t.Fatal(err)
	}
	choice := models.ApplicationChoice{ApplicationID: application.ID, Rank: 1, ProgrammeID: programme.ID}
	if err := model.Create(client.Context(), &choice); err != nil {
		t.Fatal(err)
	}

	return application
}

func decide(ids []int64, decision string, extra map[string]any, intake int64) map[string]any {
	body := map[string]any{"intake": intake, "applications": ids, "decision": decision}
	for k, v := range extra {
		body[k] = v
	}

	return body
}

func TestAdmissionsDecideApplicationsInTheReviewQueueWithoutTellingApplicants(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	f := takingApplications(t, client, 0)
	submitted(t, client, f)
	app := application(t, client, f)
	registrar, _ := staffWith(t, client, "registrar", models.ScopeUniversity, nil)
	staff := client.ActingAs(&registrar)
	ids := []int64{app.ID}

	staff.Get(reviews).AssertInertia("Students/Reviews").AssertProp("canManage", true).AssertProp("counts.to_review", float64(1)).
		AssertProp("filter.intake", float64(f.intake.ID))
	staff.PostJSON(decisions, decide(ids, "shortlisted", nil, f.intake.ID)).AssertInvalid("applications")
	staff.PostJSON(decisions, decide(ids, "not_admitted", nil, f.intake.ID)).AssertInvalid("note")
	staff.PostJSON(decisions, decide(ids, "not_admitted", map[string]any{"note": "Results below the entry rules."}, f.intake.ID)).
		AssertValid().AssertFlash("status", "decided.not_admitted")
	client.AssertDatabaseHas("applications", db.Values{
		"id": app.ID, "status": "submitted", "decision": "not_admitted", "decision_programme_id": f.onFile[0].ID,
		"decision_note": "Results below the entry rules.", "decided_by_id": registrar.ID,
	})
	client.AssertDatabaseHas("audit_events", db.Values{"action": "application.decided", "actor_id": registrar.ID})
	mine := client.ActingAs(&f.applicant).Get(f.path).Prop[map[string]any]("application")
	if _, leaked := mine["decision"]; leaked || mine["status"] != "submitted" {
		t.Fatalf("the applicant's page shows %v, want no decision before the Dean approves", mine)
	}

	staff.Delete("/staff/students/applications/"+itoa(app.ID)+"/decision").AssertValid().AssertFlash("status", "reconsidered")
	client.AssertDatabaseHas("applications", db.Values{"id": app.ID, "decision": nil})

	staff.PostJSON("/staff/students/applications/"+itoa(app.ID)+"/documents/"+itoa(app.Documents[0].ID)+"/verification", nil).AssertValid()
	staff.PostJSON(decisions, decide(ids, "shortlisted", map[string]any{"programme_id": f.other.ID}, f.intake.ID)).AssertInvalid("programme_id")
	staff.PostJSON(decisions, decide(ids, "shortlisted", nil, f.intake.ID)).AssertValid()
	queue := staff.Get(reviews+"?tab=shortlisted").AssertProp("counts.shortlisted", float64(1)).AssertProp("counts.to_review", float64(0))
	if rows := queue.Prop[[]map[string]any]("applications.data"); len(rows) != 1 || rows[0]["decided_by"] != registrar.Name {
		t.Fatalf("shortlisted = %v, want the application, decided by the registrar", rows)
	}

	client.ActingAs(&f.applicant).Upload(f.path+"/documents", map[string][]string{"key": {"birth_certificate"}},
		webtest.File{Field: "file", Name: "again.pdf", Content: []byte("%PDF-1.7 again")}).AssertValid()
	client.AssertDatabaseHas("applications", db.Values{"id": app.ID, "status": "submitted", "decision": nil})
}

func TestAShortlistNeverOutgrowsTheProgrammesPlaces(t *testing.T) {
	client := tests.New(t)
	f := takingApplications(t, client, 0)
	programme := f.onFile[0]
	if _, err := model.Query[models.IntakeProgramme]().WhereEq("admission_intake_id", f.intake.ID).
		WhereEq("programme_id", programme.ID).Update(client.Context(), db.Values{"places": 1}); err != nil {
		t.Fatal(err)
	}
	first, second := vetted(t, client, f, programme), vetted(t, client, f, programme)
	registrar, _ := staffWith(t, client, "registrar", models.ScopeUniversity, nil)
	staff := client.ActingAs(&registrar)

	staff.PostJSON(decisions, decide([]int64{first.ID, second.ID}, "shortlisted", nil, f.intake.ID)).AssertInvalid("applications")
	staff.PostJSON(decisions, decide([]int64{first.ID}, "shortlisted", nil, f.intake.ID)).AssertValid()
	staff.PostJSON(decisions, decide([]int64{first.ID}, "shortlisted", nil, f.intake.ID)).AssertValid()
	staff.PostJSON(decisions, decide([]int64{second.ID}, "shortlisted", nil, f.intake.ID)).AssertInvalid("applications")
	staff.PostJSON(decisions, decide([]int64{second.ID}, "waitlisted", nil, f.intake.ID)).AssertValid()

	places := staff.Get(reviews).Prop[[]map[string]any]("programmes")
	for _, p := range places {
		if p["programme_id"] == float64(programme.ID) && (p["places"] != float64(1) || p["shortlisted"] != float64(1)) {
			t.Fatalf("programme places = %v, want 1 place taken by the shortlist", p)
		}
	}
	client.AssertDatabaseHas("applications", db.Values{"id": second.ID, "decision": "waitlisted", "status": "in_vetting"})
}

func TestDeansFollowTheQueueAndOnlyAdmissionsDecide(t *testing.T) {
	client := tests.New(t)
	f := takingApplications(t, client, 0)
	app := vetted(t, client, f, f.onFile[0])
	chosen, err := model.Find[models.Department](client.Context(), f.onFile[0].DepartmentID)
	if err != nil {
		t.Fatal(err)
	}
	other := client.Create(factories.Faculty)
	dean, _ := staffWith(t, client, "dean", models.ScopeFaculty, &chosen.FacultyID)
	elsewhere, _ := staffWith(t, client, "dean", models.ScopeFaculty, &other.ID)
	lecturer, _ := staffWith(t, client, "lecturer", models.ScopeCourseOffering, nil)
	registrar, _ := staffWith(t, client, "registrar", models.ScopeUniversity, nil)
	ids := []int64{app.ID}

	client.ActingAs(&dean).Get(reviews).AssertInertia("Students/Reviews").AssertProp("canManage", false).AssertProp("counts.to_review", float64(1))
	client.ActingAs(&dean).PostJSON(decisions, decide(ids, "shortlisted", nil, f.intake.ID)).AssertForbidden()
	client.ActingAs(&elsewhere).Get(reviews).AssertProp("intake", nil)
	client.ActingAs(&lecturer).Get(reviews).AssertForbidden()
	client.ActingAs(&registrar).PostJSON(decisions, decide(ids, "shortlisted", nil, f.intake.ID)).AssertValid()
	client.ActingAs(&dean).Delete("/staff/students/applications/" + itoa(app.ID) + "/decision").AssertForbidden()
	client.ActingAs(&elsewhere).Delete("/staff/students/applications/" + itoa(app.ID) + "/decision").AssertNotFound()
	client.AssertDatabaseHas("applications", db.Values{"id": app.ID, "decision": "shortlisted"})
}
