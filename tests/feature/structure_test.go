package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheOrgChartShowsWhoLeadsEachUnit(t *testing.T) {
	client := tests.New(t)
	department := client.Create(factories.Department)
	dean, _ := staffWith(t, client, "dean", models.ScopeFaculty, &department.FacultyID)
	lecturer, _ := staffWith(t, client, "lecturer", models.ScopeCourseOffering, new(int64(1)))

	page := client.ActingAs(&lecturer).Get("/staff/academics/structure").AssertOK().AssertInertia("Academics/Structure").AssertProp("canEdit", false)
	if got := page.Prop[map[string]map[string]any]("deans")[itoa(department.FacultyID)]["name"]; got != dean.Name {
		t.Errorf("dean shown = %v, want %s", got, dean.Name)
	}
}

func TestRegistrarsBuildTheStructure(t *testing.T) {
	client := tests.New(t)
	registrar, _ := staffWith(t, client, "registrar", models.ScopeUniversity, nil)

	client.ActingAs(&registrar).Post("/staff/academics/faculties", url.Values{"kind": {"faculty"}, "code": {"sci"}, "name": {"Faculty of Science"}}).AssertValid()
	faculty, err := model.Query[models.Faculty]().WhereEq("code", "SCI").Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&registrar).Post("/staff/academics/departments", url.Values{"faculty_id": {itoa(faculty.ID)}, "code": {"csc"}, "name": {"Computer Science"}}).AssertValid()
	client.AssertDatabaseHas("departments", db.Values{"faculty_id": faculty.ID, "code": "CSC"})

	client.ActingAs(&registrar).Post("/staff/academics/faculties", url.Values{"kind": {"faculty"}, "code": {"SCI"}, "name": {"Again"}}).AssertInvalid("code")
	client.ActingAs(&registrar).Post("/staff/academics/faculties", url.Values{"kind": {"club"}, "code": {"X"}, "name": {"X"}}).AssertInvalid("kind")
}

func TestOnlyInstitutesNameAPartner(t *testing.T) {
	client := tests.New(t)
	registrar, _ := staffWith(t, client, "registrar", models.ScopeUniversity, nil)

	client.ActingAs(&registrar).Post("/staff/academics/faculties", url.Values{"kind": {"faculty"}, "code": {"ENG"}, "name": {"Engineering"}, "affiliated_with": {"Someone"}})
	client.AssertDatabaseHas("faculties", db.Values{"code": "ENG", "affiliated_with": nil})
}

func TestLecturersCannotChangeTheStructure(t *testing.T) {
	client := tests.New(t)
	lecturer, _ := staffWith(t, client, "lecturer", models.ScopeCourseOffering, new(int64(1)))

	client.ActingAs(&lecturer).Post("/staff/academics/faculties", url.Values{"kind": {"faculty"}, "code": {"SCI"}, "name": {"Science"}}).AssertForbidden()
}

func TestAppointingADeanReplacesTheOneBefore(t *testing.T) {
	client := tests.New(t)
	registrar, _ := staffWith(t, client, "registrar", models.ScopeUniversity, nil)
	faculty := client.Create(factories.Faculty)
	outgoing, outgoingRole := staffWith(t, client, "dean", models.ScopeFaculty, &faculty.ID)
	incoming := client.Create(factories.User)

	client.ActingAs(&registrar).Post("/staff/academics/appointments", url.Values{
		"role": {"dean"}, "unit_id": {itoa(faculty.ID)}, "user_id": {itoa(incoming.ID)},
	}).AssertValid()

	client.AssertDatabaseMissing("role_assignments", db.Values{"id": outgoingRole.ID, "expired_at": nil})
	client.AssertDatabaseHas("role_assignments", db.Values{"user_id": incoming.ID, "scope_type": "faculty", "scope_id": faculty.ID, "expired_at": nil})
	client.AssertDatabaseHas("audit_events", db.Values{"action": "appointment.made", "actor_id": registrar.ID})

	deans := client.ActingAs(&registrar).Get("/staff/academics/structure").Prop[map[string]map[string]any]("deans")
	if got := deans[itoa(faculty.ID)]["name"]; got != incoming.Name {
		t.Errorf("dean shown = %v, want %s (not %s)", got, incoming.Name, outgoing.Name)
	}
}

func TestAppointmentsNeedARealUnitAndAnActivePerson(t *testing.T) {
	client := tests.New(t)
	registrar, _ := staffWith(t, client, "registrar", models.ScopeUniversity, nil)
	faculty := client.Create(factories.Faculty)
	gone := client.Create(factories.User, func(u *models.User) { u.Status = models.UserDeactivated })

	client.ActingAs(&registrar).Post("/staff/academics/appointments", url.Values{"role": {"head_of_department"}, "unit_id": {itoa(faculty.ID + 100000)}, "user_id": {itoa(registrar.ID)}}).AssertInvalid("unit_id")
	client.ActingAs(&registrar).Post("/staff/academics/appointments", url.Values{"role": {"dean"}, "unit_id": {itoa(faculty.ID)}, "user_id": {itoa(gone.ID)}}).AssertInvalid("user_id")
}

func TestScopedRolesCannotChangeUniversityWideSetup(t *testing.T) {
	client := tests.New(t)
	department := client.Create(factories.Department)
	hod, _ := staffWith(t, client, "head_of_department", models.ScopeDepartment, &department.ID)
	as := client.ActingAs(&hod)

	as.PutJSON("/staff/setup", settings(nil)).AssertForbidden()
	as.Post("/staff/setup/campuses", url.Values{"code": {"B"}, "name": {"Second campus"}}).AssertForbidden()
	as.Post("/staff/academics/faculties", url.Values{"kind": {"faculty"}, "code": {"ART"}, "name": {"Arts"}}).AssertForbidden()
	as.Post("/staff/academics/departments", url.Values{"faculty_id": {itoa(department.FacultyID)}, "code": {"PHY"}, "name": {"Physics"}}).AssertForbidden()
	as.Post("/staff/academics/years", url.Values{"name": {"2030/31"}, "starts_on": {"2030-10-01"}, "ends_on": {"2031-07-31"}}).AssertForbidden()
	as.Post("/staff/academics/appointments", url.Values{"role": {"dean"}, "unit_id": {itoa(department.FacultyID)}, "user_id": {itoa(hod.ID)}}).AssertForbidden()

	as.Get("/staff/academics/structure").AssertOK().AssertProp("canEdit", false).AssertProp("institution.canSetUp", false)
	client.AssertDatabaseMissing("role_assignments", db.Values{"user_id": hod.ID, "scope_type": "faculty"})
}

func TestNobodyAppointsThemselves(t *testing.T) {
	client := tests.New(t)
	registrar, _ := staffWith(t, client, "registrar", models.ScopeUniversity, nil)
	faculty := client.Create(factories.Faculty)

	client.ActingAs(&registrar).Post("/staff/academics/appointments", url.Values{
		"role": {"dean"}, "unit_id": {itoa(faculty.ID)}, "user_id": {itoa(registrar.ID)},
	}).AssertInvalid("user_id")
}
