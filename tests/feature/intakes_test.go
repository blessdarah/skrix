package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type intakeFixture struct {
	registrar models.User
	year      models.AcademicYear
	programme models.Programme
	intake    models.AdmissionIntake
	path      string
}

func draftIntake(t *testing.T, client *laraveltest.Client) intakeFixture {
	t.Helper()

	registrar, _ := staffWith(t, client, "registrar", models.ScopeUniversity, nil)
	year := client.Create(factories.AcademicYear)
	programme := client.Create(factories.Programme)

	client.ActingAs(&registrar).PostJSON("/staff/students/intakes", map[string]any{
		"academic_year_id": year.ID, "name": "Main intake",
	}).AssertValid()
	intake, err := model.Query[models.AdmissionIntake]().WhereEq("academic_year_id", year.ID).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return intakeFixture{registrar, year, programme, intake, "/staff/students/intakes/" + itoa(intake.ID)}
}

func intakeForm(opens, closes date.Date, overrides map[string]any) map[string]any {
	values := map[string]any{
		"name": "Main intake", "name_fr": "Session principale",
		"opens_on": opens.String(), "closes_on": closes.String(),
		"list_due_on": closes.AddDays(14).String(), "letters_by": closes.AddDays(21).String(),
		"accept_by":   closes.AddDays(35).String(),
		"max_choices": 3, "form_fee": 10000, "acceptance_fee": 50000,
		"documents": []map[string]any{
			{"key": "birth_certificate", "label": "Birth certificate", "label_fr": "Acte de naissance", "required": true},
		},
	}
	for k, v := range overrides {
		values[k] = v
	}

	return values
}

func freshIntake(t *testing.T, client *laraveltest.Client, id int64) models.AdmissionIntake {
	t.Helper()

	intake, err := model.Find[models.AdmissionIntake](client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	return intake
}

func TestANewIntakeStartsAsADraftWithinTheAdmissionWindow(t *testing.T) {
	client := tests.New(t)
	registrar, _ := staffWith(t, client, "registrar", models.ScopeUniversity, nil)
	year := client.Create(factories.AcademicYear, func(y *models.AcademicYear) { y.Name = "2026/27" })
	window := client.Create(factories.CalendarWindow.For("academic_year", year), func(w *models.CalendarWindow) {
		w.Kind = models.WindowAdmission
	})

	client.ActingAs(&registrar).Get("/staff/students/admissions").AssertInertia("Students/Admissions").AssertProp("canManage", true)
	client.ActingAs(&registrar).PostJSON("/staff/students/intakes", map[string]any{"academic_year_id": year.ID, "name": "Main intake"}).AssertValid()
	client.ActingAs(&registrar).PostJSON("/staff/students/intakes", map[string]any{"academic_year_id": year.ID, "name": "Main intake"}).AssertValid()

	client.AssertDatabaseHas("admission_intakes", db.Values{"code": "INT-2627-MAIN-2"})
	intake, err := model.Query[models.AdmissionIntake]().WhereEq("code", "INT-2627-MAIN").Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if intake.Status != models.IntakeDraft || intake.OpensOn == nil || *intake.OpensOn != date.Of(window.OpensAt) ||
		intake.ClosesOn == nil || *intake.ClosesOn != date.Of(window.ClosesAt) || len(intake.Documents.V) != 6 {
		t.Fatalf("intake = %+v, want a draft over the window asking for the default documents", intake)
	}
	client.AssertDatabaseHas("audit_events", db.Values{"action": "admission_intake.created", "actor_id": registrar.ID})
}

func TestIntakeDatesStayInOrder(t *testing.T) {
	client := tests.New(t)
	f := draftIntake(t, client)
	today := date.Today(client.Context())

	client.ActingAs(&f.registrar).PutJSON(f.path, intakeForm(today, today.AddDays(-1), nil)).AssertInvalid("closes_on")
	client.ActingAs(&f.registrar).PutJSON(f.path, intakeForm(today.AddDays(-10), today.AddDays(-1), nil)).
		AssertInvalid("closes_on").AssertJSONPath("errors.closes_on.0", "Applications can't close on a day that has already passed.")
	client.ActingAs(&f.registrar).PutJSON(f.path, intakeForm(today, today.AddDays(30), map[string]any{
		"letters_by": today.AddDays(31).String(),
	})).AssertInvalid("letters_by")
	client.ActingAs(&f.registrar).PutJSON(f.path, intakeForm(today, today.AddDays(30), map[string]any{
		"documents": []map[string]any{{"label": " ", "label_fr": "", "required": true}},
	})).AssertInvalid("documents")

	client.ActingAs(&f.registrar).PutJSON(f.path, intakeForm(today, today.AddDays(30), map[string]any{"max_choices": 2})).AssertValid()
	intake := freshIntake(t, client, f.intake.ID)
	if intake.MaxChoices != 2 || intake.FormFee != 10000 || intake.ClosesOn == nil || *intake.ClosesOn != today.AddDays(30) {
		t.Fatalf("intake = %+v, want the saved set-up", intake)
	}
	client.AssertDatabaseHas("audit_events", db.Values{"action": "admission_intake.updated", "actor_id": f.registrar.ID})
}

func TestIntakeProgrammesAreChecked(t *testing.T) {
	client := tests.New(t)
	f := draftIntake(t, client)
	entry := func(places int, route string) map[string]any {
		return map[string]any{"programme_id": f.programme.ID, "places": places, "route": route}
	}
	path := f.path + "/programmes"

	client.ActingAs(&f.registrar).PutJSON(path, map[string]any{"programmes": []any{entry(0, "on_file")}}).AssertInvalid("programmes.0.places")
	client.ActingAs(&f.registrar).PutJSON(path, map[string]any{"programmes": []any{entry(40, "lottery")}}).AssertInvalid("programmes.0.route")
	client.ActingAs(&f.registrar).PutJSON(path, map[string]any{"programmes": []any{entry(40, "on_file"), entry(20, "on_file")}}).AssertInvalid("programmes.1")
	client.ActingAs(&f.registrar).PutJSON(path, map[string]any{"programmes": []any{
		map[string]any{"programme_id": 999999, "places": 10, "route": "on_file"},
	}}).AssertInvalid("programmes")

	client.ActingAs(&f.registrar).PutJSON(path, map[string]any{"programmes": []any{
		map[string]any{"programme_id": f.programme.ID, "places": 40, "route": "on_file", "exam_on": "2027-01-10"},
	}}).AssertValid()
	client.AssertDatabaseHas("admission_intake_programmes", db.Values{"admission_intake_id": f.intake.ID, "places": 40, "exam_on": nil})
	client.AssertDatabaseHas("audit_events", db.Values{"action": "admission_intake.programmes_set"})
}

func TestAnIntakeOpensOnlyWhenItIsReady(t *testing.T) {
	client := tests.New(t)
	f := draftIntake(t, client)
	today := date.Today(client.Context())

	client.ActingAs(&f.registrar).Get(f.path).AssertInertia("Students/Intake").AssertProp("canManage", true)
	client.ActingAs(&f.registrar).PostJSON(f.path+"/opening", nil).AssertInvalid("opens_on")
	client.ActingAs(&f.registrar).PutJSON(f.path, intakeForm(today, today.AddDays(30), nil)).AssertValid()
	client.ActingAs(&f.registrar).PostJSON(f.path+"/opening", nil).AssertInvalid("programmes")

	client.ActingAs(&f.registrar).PutJSON(f.path+"/programmes", map[string]any{"programmes": []any{
		map[string]any{"programme_id": f.programme.ID, "places": 40, "route": "concours"},
	}}).AssertValid()
	client.ActingAs(&f.registrar).PostJSON(f.path+"/opening", nil).AssertInvalid("programmes")

	client.ActingAs(&f.registrar).PutJSON(f.path+"/programmes", map[string]any{"programmes": []any{
		map[string]any{"programme_id": f.programme.ID, "places": 40, "route": "concours", "exam_on": today.AddDays(40).String()},
	}}).AssertValid()
	client.ActingAs(&f.registrar).PutJSON(f.path, intakeForm(today, today.AddDays(30), map[string]any{
		"documents": []map[string]any{{"label": "Birth certificate", "label_fr": "", "required": true}},
	})).AssertValid()
	client.ActingAs(&f.registrar).PostJSON(f.path+"/opening", nil).AssertValid().AssertFlash("status", "intakeOpened")

	intake := freshIntake(t, client, f.intake.ID)
	if intake.Status != models.IntakeOpen || intake.OpenedByID == nil || *intake.OpenedByID != f.registrar.ID || intake.OpenedAt == nil {
		t.Fatalf("intake = %+v, want it open by the Registrar", intake)
	}
	client.AssertDatabaseHas("audit_events", db.Values{"action": "admission_intake.opened", "actor_id": f.registrar.ID})
	client.ActingAs(&f.registrar).PostJSON(f.path+"/opening", nil).AssertForbidden()
}

func TestAnOpenIntakeOnlyGivesApplicantsMoreTime(t *testing.T) {
	client := tests.New(t)
	f := openIntake(t, client)
	today := date.Today(client.Context())

	client.ActingAs(&f.registrar).PutJSON(f.path, intakeForm(today, today.AddDays(29), nil)).AssertInvalid("closes_on")
	client.ActingAs(&f.registrar).PutJSON(f.path, intakeForm(today.AddDays(-5), today.AddDays(45), map[string]any{
		"form_fee": 1, "max_choices": 1,
	})).AssertValid()

	intake := freshIntake(t, client, f.intake.ID)
	if *intake.ClosesOn != today.AddDays(45) || *intake.OpensOn != today || intake.FormFee != 10000 || intake.MaxChoices != 3 {
		t.Fatalf("intake = %+v, want only the later dates saved", intake)
	}
	client.ActingAs(&f.registrar).PutJSON(f.path+"/programmes", map[string]any{"programmes": []any{
		map[string]any{"programme_id": f.programme.ID, "places": 90, "route": "on_file"},
	}}).AssertForbidden()
	client.ActingAs(&f.registrar).Delete(f.path).AssertForbidden()
}

func openIntake(t *testing.T, client *laraveltest.Client) intakeFixture {
	t.Helper()

	f := draftIntake(t, client)
	today := date.Today(client.Context())
	client.ActingAs(&f.registrar).PutJSON(f.path+"/programmes", map[string]any{"programmes": []any{
		map[string]any{"programme_id": f.programme.ID, "places": 40, "route": "on_file"},
	}}).AssertValid()
	client.ActingAs(&f.registrar).PutJSON(f.path, intakeForm(today, today.AddDays(30), nil)).AssertValid()
	client.ActingAs(&f.registrar).PostJSON(f.path+"/opening", nil).AssertValid()

	return f
}

func TestIntakesCloseByHandOrOnceTheirClosingDayPasses(t *testing.T) {
	client := tests.New(t)
	f := openIntake(t, client)

	client.Command("intakes:close").AssertSuccessful()
	if freshIntake(t, client, f.intake.ID).Status != models.IntakeOpen {
		t.Fatal("an intake still within its dates was closed")
	}
	client.Travel(31 * 24 * time.Hour)
	client.Command("intakes:close").AssertSuccessful()
	if intake := freshIntake(t, client, f.intake.ID); intake.Status != models.IntakeClosed || intake.ClosedAt == nil {
		t.Fatalf("intake = %+v, want it closed by the sweep", intake)
	}
	client.AssertDatabaseHas("audit_events", db.Values{"action": "admission_intake.closed", "actor_id": nil})
	client.ActingAs(&f.registrar).PostJSON(f.path+"/closure", nil).AssertForbidden()
	client.ActingAs(&f.registrar).PutJSON(f.path, intakeForm(date.Today(client.Context()), date.Today(client.Context()).AddDays(9), nil)).AssertForbidden()

	other := openIntake(t, client)
	client.ActingAs(&other.registrar).PostJSON(other.path+"/closure", nil).AssertValid().AssertFlash("status", "intakeClosed")
	client.AssertDatabaseHas("admission_intakes", db.Values{"id": other.intake.ID, "status": models.IntakeClosed})
}

func TestOnlyDraftIntakesCanBeDiscarded(t *testing.T) {
	client := tests.New(t)
	f := draftIntake(t, client)

	client.ActingAs(&f.registrar).Delete(f.path).AssertRedirect("/staff/students/admissions")
	client.AssertDatabaseMissing("admission_intakes", db.Values{"id": f.intake.ID})
	client.AssertDatabaseHas("audit_events", db.Values{"action": "admission_intake.discarded", "actor_id": f.registrar.ID})
}

func TestDeansFollowIntakesAndOthersStayOut(t *testing.T) {
	client := tests.New(t)
	f := draftIntake(t, client)
	faculty := client.Create(factories.Faculty)
	dean, _ := staffWith(t, client, "dean", models.ScopeFaculty, &faculty.ID)
	lecturer, _ := staffWith(t, client, "lecturer", models.ScopeCourseOffering, nil)
	bursar, _ := staffWith(t, client, "bursar", models.ScopeUniversity, nil)

	client.ActingAs(&dean).Get(f.path).AssertInertia("Students/Intake").AssertProp("canManage", false)
	client.ActingAs(&dean).Get("/staff/students/admissions").AssertOK()
	client.ActingAs(&dean).PostJSON("/staff/students/intakes", map[string]any{"academic_year_id": f.year.ID, "name": "Late intake"}).AssertForbidden()
	client.ActingAs(&dean).Delete(f.path).AssertForbidden()
	client.ActingAs(&dean).PostJSON(f.path+"/opening", nil).AssertForbidden()

	for _, outsider := range []models.User{lecturer, bursar} {
		client.ActingAs(&outsider).Get("/staff/students/admissions").AssertForbidden()
		client.ActingAs(&outsider).Get(f.path).AssertForbidden()
	}
}
