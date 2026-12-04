package feature_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdmissionsStaffCheckEachDocumentAndAskForClearerCopies(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	f := takingApplications(t, client, 0)
	as := client.ActingAs(&f.applicant)
	complete(t, client, f)
	as.Upload(f.path+"/documents", map[string][]string{"key": {"photo"}},
		webtest.File{Field: "file", Name: "photo.png", Content: []byte("\x89PNG\r\n\x1a\n")}).AssertValid()
	as.Post(f.submission, nil).AssertRedirect(f.path)
	registrar, _ := staffWith(t, client, "registrar", models.ScopeUniversity, nil)
	staff := client.ActingAs(&registrar)

	list := staff.Get("/staff/students/applications").AssertInertia("Students/Applications")
	if rows := list.Prop[[]map[string]any]("applications"); len(rows) != 1 {
		t.Fatalf("applications = %v, want the one submitted", rows)
	}
	app := application(t, client, f)
	record := "/staff/students/applications/" + itoa(app.ID)
	documents := staff.Get(record).AssertInertia("Students/Application").AssertProp("canManage", true).
		AssertProp("reviewable", true).Prop[[]map[string]any]("documents")
	if len(documents) != 2 || documents[0]["url"] == "" {
		t.Fatalf("documents = %v, want both with a link to the file", documents)
	}
	var birth, photo models.ApplicationDocument
	for _, d := range app.Documents {
		if d.Key == "birth_certificate" {
			birth = d
		} else {
			photo = d
		}
	}

	request := record + "/documents/" + itoa(birth.ID) + "/requests"
	today := date.Today(client.Context())
	staff.PostJSON(request, map[string]any{"due_on": today.AddDays(7).String()}).AssertInvalid("note")
	staff.PostJSON(request, map[string]any{"note": "Blurred", "due_on": today.String()}).AssertInvalid("due_on")
	staff.PostJSON(request, map[string]any{"note": "Blurred", "due_on": f.intake.ClosesOn.AddDays(1).String()}).AssertInvalid("due_on")
	staff.PostJSON(request, map[string]any{"note": "The photo is blurred.", "due_on": today.AddDays(7).String()}).
		AssertValid().AssertFlash("status", "copyRequested")
	client.AssertDatabaseHas("application_documents", db.Values{
		"id": birth.ID, "status": "rejected", "note": "The photo is blurred.", "reviewed_by_id": registrar.ID,
	})
	client.AssertDatabaseHas("applications", db.Values{"id": app.ID, "status": "needs_info"})
	client.AssertDatabaseHas("audit_events", db.Values{"action": "application.document_requested", "actor_id": registrar.ID})

	as.Upload(f.path+"/documents", map[string][]string{"key": {"birth_certificate"}},
		webtest.File{Field: "file", Name: "clearer.pdf", Content: []byte("%PDF-1.7 sharp")}).AssertValid()
	app = application(t, client, f)
	var replaced models.ApplicationDocument
	for _, d := range app.Documents {
		if d.Key == "birth_certificate" {
			replaced = d
		}
	}
	if app.Status != models.ApplicationSubmitted || replaced.Status != models.DocumentUploaded ||
		replaced.PreviousStoredFileID == nil || *replaced.PreviousStoredFileID != birth.StoredFileID {
		t.Fatalf("application %s with %+v, want it submitted again keeping the earlier file", app.Status, replaced)
	}

	staff.PostJSON(record+"/documents/"+itoa(replaced.ID)+"/verification", nil).AssertValid()
	client.AssertDatabaseHas("applications", db.Values{"id": app.ID, "status": "submitted"})
	staff.PostJSON(record+"/documents/"+itoa(photo.ID)+"/verification", nil).AssertValid().AssertFlash("status", "documentVerified")
	client.AssertDatabaseHas("applications", db.Values{"id": app.ID, "status": "in_vetting"})
	staff.PostJSON(record+"/documents/"+itoa(photo.ID)+"/verification", nil).AssertForbidden()

	history := staff.Get(record).Prop[[]map[string]any]("history")
	if len(history) == 0 || history[0]["action"] != "application.document_verified" || history[0]["actor"] != registrar.Name {
		t.Fatalf("history = %v, want the latest verification first, by the registrar", history)
	}
}

func TestDeansReadApplicationRecordsAndOthersStayOut(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	f := takingApplications(t, client, 0)
	submitted(t, client, f)
	app := application(t, client, f)
	record := "/staff/students/applications/" + itoa(app.ID)
	verify := record + "/documents/" + itoa(app.Documents[0].ID) + "/verification"
	faculty := client.Create(factories.Faculty)
	dean, _ := staffWith(t, client, "dean", models.ScopeFaculty, &faculty.ID)
	lecturer, _ := staffWith(t, client, "lecturer", models.ScopeCourseOffering, nil)

	client.ActingAs(&dean).Get(record).AssertInertia("Students/Application").AssertProp("canManage", false)
	client.ActingAs(&dean).PostJSON(verify, nil).AssertForbidden()
	client.ActingAs(&lecturer).Get("/staff/students/applications").AssertForbidden()
	client.ActingAs(&lecturer).Get(record).AssertForbidden()
	client.ActingAs(&f.applicant).Get(record).AssertForbidden()
	client.AssertDatabaseHas("application_documents", db.Values{"id": app.Documents[0].ID, "status": "uploaded"})
}
