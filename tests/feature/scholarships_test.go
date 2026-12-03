package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func meritScheme(yearID int64, overrides map[string]any) map[string]any {
	values := map[string]any{
		"academic_year_id": yearID,
		"name":             "Vice-Chancellor's Merit Award",
		"kind":             "full",
		"value":            0,
		"covers":           []string{"Tuition"},
		"covers_penalties": false,
		"rules": []map[string]any{
			{"field": "cgpa", "op": "gte", "value": "3.6"},
			{"field": "level", "op": "gte", "value": "300"},
		},
		"renewal":    "while_eligible",
		"budget_cap": 2500000,
		"sponsor":    "",
	}
	for k, v := range overrides {
		values[k] = v
	}

	return values
}

func TestTheBursarDraftsASchemeAndTheVCApprovesIt(t *testing.T) {
	client := tests.New(t)
	bursar, _ := staffWith(t, client, "bursar", models.ScopeUniversity, nil)
	vc, _ := staffWith(t, client, "vice_chancellor", models.ScopeUniversity, nil)
	year := client.Create(factories.AcademicYear)

	client.ActingAs(&bursar).PostJSON("/staff/money/scholarships", meritScheme(year.ID, nil)).AssertValid().AssertFlash("status", "schemeSaved")
	scheme, err := model.Query[models.ScholarshipScheme]().WhereEq("academic_year_id", year.ID).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if scheme.Code != "VCM" || scheme.Value != 100 || scheme.Status != models.SchemeDraft || scheme.Sponsor != nil {
		t.Fatalf("scheme = %+v, want draft VCM at 100%% funded by the university", scheme)
	}
	path := "/staff/money/scholarships/" + itoa(scheme.ID)

	client.ActingAs(&bursar).PostJSON("/staff/money/scholarships", meritScheme(year.ID, map[string]any{"name": "Vice Chancellor Medal"})).AssertValid()
	client.AssertDatabaseHas("scholarship_schemes", db.Values{"academic_year_id": year.ID, "code": "VCM2"})

	client.ActingAs(&bursar).Get(path).AssertInertia("Money/Scholarship").AssertProp("canEdit", true)
	client.ActingAs(&vc).PostJSON(path+"/submission", nil).AssertForbidden()
	client.ActingAs(&bursar).PutJSON(path, meritScheme(year.ID, map[string]any{"budget_cap": 3000000, "submit": true})).
		AssertValid().AssertFlash("status", "schemeSubmitted")

	fresh, err := model.Find[models.ScholarshipScheme](client.Context(), scheme.ID)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.Status != models.SchemeSubmitted || fresh.ApprovalRequestID == nil || fresh.BudgetCap != 3000000 {
		t.Fatalf("want submitted with the new cap and a request, got %+v", fresh)
	}
	client.ActingAs(&bursar).PutJSON(path, meritScheme(year.ID, nil)).AssertForbidden()

	client.ActingAs(&vc).Post("/staff/inbox/"+itoa(*fresh.ApprovalRequestID)+"/approval", nil).AssertRedirect("/staff/inbox")
	client.AssertDatabaseHas("scholarship_schemes", db.Values{"id": scheme.ID, "status": models.SchemeApproved})
	client.ActingAs(&bursar).Delete(path).AssertForbidden()
	client.AssertDatabaseHas("audit_events", db.Values{"action": "scholarship_scheme.updated", "actor_id": bursar.ID})
}

func TestSchemeInputIsChecked(t *testing.T) {
	client := tests.New(t)
	bursar, _ := staffWith(t, client, "bursar", models.ScopeUniversity, nil)
	year := client.Create(factories.AcademicYear)

	client.ActingAs(&bursar).PostJSON("/staff/money/scholarships", meritScheme(year.ID, map[string]any{"kind": "fixed", "value": 60000, "budget_cap": 50000})).
		AssertInvalid("budget_cap")
	client.ActingAs(&bursar).PostJSON("/staff/money/scholarships", meritScheme(year.ID, map[string]any{"kind": "percentage", "value": 150})).
		AssertInvalid("value")
	client.ActingAs(&bursar).PostJSON("/staff/money/scholarships", meritScheme(year.ID, map[string]any{"covers": []string{}})).
		AssertInvalid("covers")
	client.ActingAs(&bursar).PostJSON("/staff/money/scholarships", meritScheme(year.ID, map[string]any{
		"rules": []map[string]any{{"field": "cgpa", "op": "gte", "value": "5"}},
	})).AssertInvalid("rules")
	client.ActingAs(&bursar).PostJSON("/staff/money/scholarships", meritScheme(year.ID, map[string]any{
		"rules": []map[string]any{{"field": "salary", "op": "gte", "value": "1"}},
	})).AssertInvalid("rules")
	client.ActingAs(&bursar).PostJSON("/staff/money/scholarships", meritScheme(year.ID, map[string]any{"renewal": "forever"})).
		AssertInvalid("renewal")
	client.AssertDatabaseMissing("scholarship_schemes", db.Values{"academic_year_id": year.ID})
}

func TestOnlyFinanceStaffSeeSchemesAndOnlyTheBursarSetsThem(t *testing.T) {
	client := tests.New(t)
	year := client.Create(factories.AcademicYear, func(y *models.AcademicYear) { y.IsCurrent = true })
	bursar, _ := staffWith(t, client, "bursar", models.ScopeUniversity, nil)
	faculty := client.Create(factories.Faculty)
	dean, _ := staffWith(t, client, "dean", models.ScopeFaculty, &faculty.ID)
	hod, _ := staffWith(t, client, "head_of_department", models.ScopeDepartment, new(int64(1)))

	client.ActingAs(&bursar).PostJSON("/staff/money/scholarships", meritScheme(year.ID, nil)).AssertValid()
	scheme, err := model.Query[models.ScholarshipScheme]().WhereEq("academic_year_id", year.ID).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := "/staff/money/scholarships/" + itoa(scheme.ID)

	client.ActingAs(&dean).Get("/staff/money/scholarships?year="+itoa(year.ID)).AssertInertia("Money/Scholarships").AssertProp("canEdit", false)
	client.ActingAs(&dean).Get(path).AssertOK().AssertProp("canEdit", false)
	client.ActingAs(&dean).PutJSON(path, meritScheme(year.ID, nil)).AssertForbidden()
	client.ActingAs(&dean).PostJSON("/staff/money/scholarships", meritScheme(year.ID, nil)).AssertForbidden()

	client.ActingAs(&bursar).Get("/staff/money/scholarships").AssertProp("money.counts.scholarships", 1)
	client.ActingAs(&hod).Get("/staff/money/scholarships").AssertInertia("Money/Scholarships").AssertProp("locked", true).AssertProp("money.counts.scholarships", 0)
	client.ActingAs(&hod).Get(path).AssertForbidden()

	client.ActingAs(&bursar).Delete(path).AssertFlash("status", "schemeDiscarded")
	client.AssertDatabaseMissing("scholarship_schemes", db.Values{"id": scheme.ID})
}
