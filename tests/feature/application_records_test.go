package feature_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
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
	if rows := list.Prop[[]map[string]any]("applications.data"); len(rows) != 1 {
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

func TestAdmissionsRecordsStayWithinTheRolesFaculty(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	f := takingApplications(t, client, 0)
	submitted(t, client, f)
	app := application(t, client, f)
	record := "/staff/students/applications/" + itoa(app.ID)
	document := record + "/documents/" + itoa(app.Documents[0].ID)
	chosen, err := model.Find[models.Department](client.Context(), f.onFile[0].DepartmentID)
	if err != nil {
		t.Fatal(err)
	}
	other := client.Create(factories.Faculty)
	dean, _ := staffWith(t, client, "dean", models.ScopeFaculty, &chosen.FacultyID)
	elsewhere, _ := staffWith(t, client, "dean", models.ScopeFaculty, &other.ID)
	lecturer, _ := staffWith(t, client, "lecturer", models.ScopeCourseOffering, nil)

	own := client.ActingAs(&dean)
	if rows := own.Get("/staff/students/applications").Prop[[]map[string]any]("applications.data"); len(rows) != 1 {
		t.Fatalf("the faculty's dean sees %v, want the application choosing its programme", rows)
	}
	own.Get(record).AssertInertia("Students/Application").AssertProp("canManage", false)
	own.PostJSON(document+"/verification", nil).AssertForbidden()
	own.PostJSON(document+"/requests", map[string]any{"note": "Blurred"}).AssertForbidden()
	own.Get("/staff/students/intakes/" + itoa(f.intake.ID)).AssertOK()

	away := client.ActingAs(&elsewhere)
	away.Get("/staff/students/applications").AssertProp("intake", nil)
	away.Get(record).AssertNotFound()
	away.PostJSON(document+"/verification", nil).AssertNotFound()
	away.PostJSON(document+"/requests", map[string]any{"note": "Blurred"}).AssertNotFound()
	away.Get("/staff/students/intakes/" + itoa(f.intake.ID)).AssertNotFound()
	if got := away.Get("/staff/students/admissions").Prop[[]map[string]any]("intakes"); len(got) != 0 {
		t.Fatalf("another faculty's dean sees intakes %v, want none", got)
	}

	client.ActingAs(&lecturer).Get("/staff/students/applications").AssertForbidden()
	client.ActingAs(&lecturer).Get(record).AssertForbidden()
	client.ActingAs(&f.applicant).Get(record).AssertForbidden()
	client.AssertDatabaseHas("application_documents", db.Values{"id": app.Documents[0].ID, "status": "uploaded"})
}

func TestTheApplicationsListShowsOnlyWhatTheTableNeedsAPageAtATime(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	f := takingApplications(t, client, 0)
	submitted(t, client, f)
	for range 26 {
		applicant := client.Create(factories.User)
		draft := models.Application{AdmissionIntakeID: f.intake.ID, UserID: applicant.ID}
		if err := model.Create(client.Context(), &draft); err != nil {
			t.Fatal(err)
		}
	}
	registrar, _ := staffWith(t, client, "registrar", models.ScopeUniversity, nil)
	staff := client.ActingAs(&registrar)

	first := staff.Get("/staff/students/applications").AssertProp("counts.all", float64(27)).
		AssertProp("counts.draft", float64(26)).AssertProp("counts.submitted", float64(1)).
		AssertProp("applications.total", float64(27))
	rows := first.Prop[[]map[string]any]("applications.data")
	if len(rows) != 25 {
		t.Fatalf("first page has %d rows, want 25", len(rows))
	}
	for _, key := range []string{"address", "emergency_phone", "id_last4", "exam", "date_of_birth", "user"} {
		if _, ok := rows[0][key]; ok {
			t.Fatalf("row carries %q, want only what the table shows: %v", key, rows[0])
		}
	}
	if got := staff.Get("/staff/students/applications?page=2").Prop[[]map[string]any]("applications.data"); len(got) != 2 {
		t.Fatalf("second page has %d rows, want 2", len(got))
	}

	only := staff.Get("/staff/students/applications?status=submitted").Prop[[]map[string]any]("applications.data")
	if len(only) != 1 || only[0]["applicant"] != f.applicant.Name || only[0]["documents"] != float64(1) || only[0]["first_choice"] == nil {
		t.Fatalf("submitted rows = %v, want the one submitted application with its summary", only)
	}
}
