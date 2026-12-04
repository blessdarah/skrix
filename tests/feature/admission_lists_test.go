package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const lists = "/staff/students/admission-lists"

func closeIntake(t *testing.T, client *laraveltest.Client, intake models.AdmissionIntake) {
	t.Helper()

	if _, err := model.Query[models.AdmissionIntake]().WhereEq("id", intake.ID).
		Update(client.Context(), db.Values{"status": models.IntakeClosed}); err != nil {
		t.Fatal(err)
	}
}

func facultyOf(t *testing.T, client *laraveltest.Client, programme models.Programme) int64 {
	t.Helper()

	department, err := model.Find[models.Department](client.Context(), programme.DepartmentID)
	if err != nil {
		t.Fatal(err)
	}

	return department.FacultyID
}

func TestTheDeanApprovesAFacultysAdmissionListAndOnlyThenApplicantsHear(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	f := takingApplications(t, client, 0)
	programme := f.onFile[0]
	faculty := facultyOf(t, client, programme)
	admit, wait, refuse := vetted(t, client, f, programme), vetted(t, client, f, programme), vetted(t, client, f, programme)
	elsewhere := vetted(t, client, f, f.onFile[1])
	registrar, _ := staffWith(t, client, "registrar", models.ScopeUniversity, nil)
	dean, _ := staffWith(t, client, "dean", models.ScopeFaculty, &faculty)
	otherFaculty := facultyOf(t, client, f.onFile[1])
	otherDean, _ := staffWith(t, client, "dean", models.ScopeFaculty, &otherFaculty)
	staff, asDean := client.ActingAs(&registrar), client.ActingAs(&dean)
	send := map[string]any{"intake": f.intake.ID, "faculty_id": faculty, "comment": "All verified."}

	current, previous := client.Create(factories.StoredFile), client.Create(factories.StoredFile)
	if err := model.Create(client.Context(), &models.ApplicationDocument{
		ApplicationID: admit.ID, Key: "birth_certificate", StoredFileID: current.ID, Status: models.DocumentVerified, PreviousStoredFileID: &previous.ID,
	}); err != nil {
		t.Fatal(err)
	}

	staff.PostJSON(decisions, decide([]int64{admit.ID}, "shortlisted", nil, f.intake.ID)).AssertValid()
	staff.PostJSON(decisions, decide([]int64{wait.ID}, "waitlisted", nil, f.intake.ID)).AssertValid()
	staff.PostJSON(lists, send).AssertInvalid("faculty_id")
	closeIntake(t, client, f.intake)
	staff.PostJSON(lists, send).AssertInvalid("faculty_id")
	staff.PostJSON(decisions, decide([]int64{refuse.ID}, "not_admitted", map[string]any{"note": "Below the entry rules."}, f.intake.ID)).AssertValid()
	staff.Get(reviews+"?intake="+itoa(f.intake.ID)).AssertProp("faculties.0.list_id", nil)
	asDean.PostJSON(lists, send).AssertForbidden()

	staff.PostJSON(lists, send).AssertValid().AssertFlash("status", "list.sent")
	list, err := model.Query[models.AdmissionList]().WhereEq("admission_intake_id", f.intake.ID).WhereEq("faculty_id", faculty).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := lists + "/" + itoa(list.ID)
	client.AssertDatabaseHas("admission_lists", db.Values{"id": list.ID, "status": "pending", "version": 1, "sent_by_id": registrar.ID})
	client.AssertDatabaseHas("applications", db.Values{"id": admit.ID, "admission_list_id": list.ID, "status": "in_vetting"})
	client.AssertDatabaseHas("applications", db.Values{"id": elsewhere.ID, "admission_list_id": nil})
	client.AssertDatabaseHas("approval_requests", db.Values{"subject_type": "admission_list", "subject_id": list.ID, "waiting_role_key": "dean", "waiting_scope_id": faculty})
	staff.PostJSON(lists, send).AssertInvalid("faculty_id")

	staff.PostJSON(decisions, decide([]int64{wait.ID}, "not_admitted", map[string]any{"note": "Changed my mind."}, f.intake.ID)).AssertInvalid("applications")
	staff.Delete("/staff/students/applications/" + itoa(wait.ID) + "/decision").AssertForbidden()

	asDean.Get(path).AssertInertia("Students/AdmissionList").AssertProp("canDecide", true).AssertProp("canManage", false).
		AssertProp("counts.shortlisted", float64(1)).AssertProp("counts.waitlisted", float64(1)).AssertProp("counts.not_admitted", float64(1)).
		AssertProp("trail.0.action", "submitted").AssertProp("trail.0.comment", "All verified.")
	asDean.Get(path+"?tab=not_admitted").AssertProp("applications.data.0.note", "Below the entry rules.")
	staff.Get(path).AssertProp("canDecide", false).AssertProp("canManage", true)
	staff.PostJSON(path+"/approval", nil).AssertNotFound()
	client.ActingAs(&otherDean).Get(path).AssertNotFound()

	asDean.PostJSON(path+"/return", nil).AssertInvalid("comment")
	asDean.PostJSON(path+"/return", map[string]any{"comment": "Waitlist one more for BSc."}).AssertRedirect(path)
	client.AssertDatabaseHas("admission_lists", db.Values{"id": list.ID, "status": "returned"})
	staff.Delete("/staff/students/applications/" + itoa(wait.ID) + "/decision").AssertValid()
	staff.PostJSON(decisions, decide([]int64{wait.ID}, "waitlisted", nil, f.intake.ID)).AssertValid()

	staff.PostJSON(lists, send).AssertRedirect(path)
	client.AssertDatabaseHas("admission_lists", db.Values{"id": list.ID, "status": "pending", "version": 2})
	asDean.PostJSON(path+"/approval", map[string]any{"comment": "Approved."}).AssertRedirect(path).AssertFlash("status", "list.approved")

	client.AssertDatabaseHas("admission_lists", db.Values{"id": list.ID, "status": "approved"})
	client.AssertDatabaseHas("applications", db.Values{"id": admit.ID, "status": "admitted"})
	client.AssertDatabaseHas("applications", db.Values{"id": wait.ID, "status": "waitlisted"})
	client.AssertDatabaseHas("applications", db.Values{"id": refuse.ID, "status": "not_admitted"})
	client.AssertDatabaseHas("applications", db.Values{"id": elsewhere.ID, "status": "in_vetting"})
	client.AssertDatabaseHas("application_documents", db.Values{"application_id": admit.ID, "previous_stored_file_id": nil})
	client.AssertDatabaseMissing("stored_files", db.Values{"id": previous.ID})
	client.AssertDatabaseHas("stored_files", db.Values{"id": current.ID})
	asDean.Get(path).AssertProp("canDecide", false).AssertProp("trail.3.action", "approved")
	staff.PostJSON(lists, send).AssertInvalid("faculty_id")
}
