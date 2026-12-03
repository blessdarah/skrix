package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/calendar"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestWindowsGateByTimeAndScope(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	department := client.Create(factories.Department)
	sibling := client.Create(factories.Department)

	client.Create(factories.CalendarWindow, func(w *models.CalendarWindow) { w.Kind = models.WindowRegistration })
	client.Create(factories.CalendarWindow, func(w *models.CalendarWindow) {
		w.Kind, w.ScopeType, w.ScopeID = models.WindowMarksEntry, models.ScopeFaculty, &department.FacultyID
	})
	client.Create(factories.CalendarWindow, func(w *models.CalendarWindow) {
		w.Kind = models.WindowExams
		w.OpensAt, w.ClosesAt = client.Now().Add(48*time.Hour), client.Now().Add(72*time.Hour)
	})

	check := func(kind models.WindowKind, scope calendar.Scope, want bool) {
		t.Helper()
		open, err := calendar.IsWindowOpen(ctx, kind, scope)
		if err != nil {
			t.Fatal(err)
		}
		if open != want {
			t.Errorf("IsWindowOpen(%s, %+v) = %v, want %v", kind, scope, open, want)
		}
	}

	check(models.WindowRegistration, calendar.Department(department.ID), true)
	check(models.WindowMarksEntry, calendar.Department(department.ID), true)
	check(models.WindowMarksEntry, calendar.Faculty(department.FacultyID), true)
	check(models.WindowMarksEntry, calendar.Department(sibling.ID), false)
	check(models.WindowMarksEntry, calendar.University, false)
	check(models.WindowExams, calendar.University, false)

	client.Travel(49 * time.Hour)
	check(models.WindowExams, calendar.University, true)
}

func TestOnlyOneAcademicYearIsCurrent(t *testing.T) {
	client := tests.New(t)
	registrar, _ := staffWith(t, client, "registrar", models.ScopeUniversity, nil)
	old := client.Create(factories.AcademicYear, func(y *models.AcademicYear) { y.IsCurrent = true })

	client.ActingAs(&registrar).Post("/staff/academics/years", url.Values{
		"name": {"2027/28"}, "starts_on": {"2027-10-01"}, "ends_on": {"2028-07-31"}, "is_current": {"true"},
	}).AssertValid()

	client.AssertDatabaseHas("academic_years", db.Values{"name": "2027/28", "is_current": true})
	client.AssertDatabaseHas("academic_years", db.Values{"id": old.ID, "is_current": false})

	current, err := calendar.Current(client.Context())
	if err != nil || current == nil || current.Name != "2027/28" {
		t.Errorf("current year = %+v (%v)", current, err)
	}
}

func TestSemestersAndWindowsMustFitTheirYear(t *testing.T) {
	client := tests.New(t)
	registrar, _ := staffWith(t, client, "registrar", models.ScopeUniversity, nil)
	year := client.Create(factories.AcademicYear)
	base := "/staff/academics/years/" + itoa(year.ID)
	before := year.StartsOn.AddDays(-1).String()

	client.ActingAs(&registrar).Post(base+"/semesters", url.Values{
		"number": {"1"}, "name": {"First"}, "starts_on": {before}, "ends_on": {year.EndsOn.String()},
	}).AssertInvalid("starts_on")

	client.ActingAs(&registrar).Post(base+"/windows", url.Values{
		"kind": {"registration"}, "scope_type": {"university"},
		"opens_at": {"2027-01-10T08:00:00Z"}, "closes_at": {"2027-01-09T08:00:00Z"},
	}).AssertInvalid("closes_at")

	client.ActingAs(&registrar).Post(base+"/windows", url.Values{
		"kind": {"registration"}, "scope_type": {"faculty"},
		"opens_at": {"2027-01-10T08:00:00Z"}, "closes_at": {"2027-01-20T08:00:00Z"},
	}).AssertInvalid("scope_id")

	client.ActingAs(&registrar).Post(base+"/windows", url.Values{
		"kind": {"registration"}, "scope_type": {"university"}, "scope_id": {"5"},
		"opens_at": {"2027-01-10T08:00:00Z"}, "closes_at": {"2027-01-20T08:00:00Z"},
	}).AssertValid()

	window, err := model.Query[models.CalendarWindow]().WhereEq("academic_year_id", year.ID).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if window.ScopeID != nil {
		t.Errorf("a university-wide window shouldn't keep a scope id, got %d", *window.ScopeID)
	}
}

func TestTheCalendarPageListsYearsForStaff(t *testing.T) {
	client := tests.New(t)
	lecturer, _ := staffWith(t, client, "lecturer", models.ScopeCourseOffering, new(int64(1)))
	client.Create(factories.CalendarWindow)

	client.ActingAs(&lecturer).Get("/staff/academics/calendar").AssertOK().AssertInertia("Academics/Calendar").AssertProp("canEdit", false)
}
