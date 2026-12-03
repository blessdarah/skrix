package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/ledger"
	"app/models"
	"app/tests"
)

type awardFixture struct {
	ledgerFixture
	scheme  models.ScholarshipScheme
	other   models.User
	dean    models.User
	bursar  models.User
	faculty int64
}

// tuitionWaiver is an approved full tuition waiver with room for one
// 100,000 XAF award, and two invoiced L200 students to nominate.
func tuitionWaiver(t *testing.T, client *laraveltest.Client, rules []models.SchemeRule) awardFixture {
	t.Helper()

	ctx := client.Context()
	f := approvedFees(t, client)
	other, _ := staffWith(t, client, "student", models.ScopeSelf, nil)
	for _, student := range []models.User{f.student, other} {
		if _, err := ledger.Issue(ctx, student, f.structure, f.programme.ID, 200, models.CategoryNational, nil); err != nil {
			t.Fatal(err)
		}
	}
	department, err := model.Find[models.Department](ctx, f.programme.DepartmentID)
	if err != nil {
		t.Fatal(err)
	}
	scheme := models.ScholarshipScheme{
		AcademicYearID: f.structure.AcademicYearID, Code: "VCM", Name: "Vice-Chancellor's Merit Award",
		Kind: models.SchemeFull, Value: 100, Covers: db.NewJSON([]string{"Tuition"}), Conditions: db.NewJSON(rules),
		Renewal: models.RenewalNone, BudgetCap: 150000, Status: models.SchemeApproved,
	}
	bursar, _ := staffWith(t, client, "bursar", models.ScopeUniversity, nil)
	scheme.CreatedByID = bursar.ID
	if err := model.Create(ctx, &scheme); err != nil {
		t.Fatal(err)
	}
	dean, _ := staffWith(t, client, "dean", models.ScopeFaculty, &department.FacultyID)

	return awardFixture{f, scheme, other, dean, bursar, department.FacultyID}
}

func (a awardFixture) path() string {
	return "/staff/money/scholarships/" + itoa(a.scheme.ID)
}

func TestADeanNominatesAndTheBursarApprovesWithinTheBudget(t *testing.T) {
	client := tests.New(t)
	a := tuitionWaiver(t, client, []models.SchemeRule{{Field: "cgpa", Op: "gte", Value: "3.6"}, {Field: "level", Op: "gte", Value: "200"}})

	page := client.ActingAs(&a.dean).Get(a.path() + "/nominations/create").AssertInertia("Money/ScholarshipNominate")
	candidates := page.Prop[[]map[string]any]("candidates")
	if len(candidates) != 2 || candidates[0]["amount"] != float64(100000) || len(candidates[0]["unchecked"].([]any)) != 1 {
		t.Fatalf("candidates = %v, want both students at 100,000 with CGPA unchecked", candidates)
	}
	elsewhere := client.Create(factories.Faculty)
	otherDean, _ := staffWith(t, client, "dean", models.ScopeFaculty, &elsewhere.ID)
	if got := client.ActingAs(&otherDean).Get(a.path() + "/nominations/create").Prop[[]map[string]any]("candidates"); len(got) != 0 {
		t.Fatalf("another faculty's dean sees %d candidates, want none", len(got))
	}

	client.ActingAs(&a.dean).PostJSON(a.path()+"/nominations", map[string]any{"students": []int64{a.student.ID, a.other.ID}}).AssertValid()
	nomination, err := model.Query[models.ScholarshipNomination]().With("awards").WhereEq("scholarship_scheme_id", a.scheme.ID).Sole(client.Context())
	if err != nil || len(nomination.Awards) != 2 {
		t.Fatalf("nomination = %+v, %v; want two awards", nomination, err)
	}
	client.ActingAs(&a.dean).PostJSON(a.path()+"/nominations", map[string]any{"students": []int64{a.student.ID}}).AssertInvalid("students")

	decision := a.path() + "/nominations/" + itoa(nomination.ID) + "/decision"
	both := map[string]any{"approve": []int64{nomination.Awards[0].ID, nomination.Awards[1].ID}}
	client.ActingAs(&a.dean).PostJSON(decision, both).AssertForbidden()
	client.ActingAs(&a.bursar).PostJSON(decision, both).AssertInvalid("approve")

	first := nomination.Awards[0]
	if first.UserID != a.student.ID {
		first = nomination.Awards[1]
	}
	client.ActingAs(&a.bursar).PostJSON(decision, map[string]any{"approve": []int64{first.ID}}).AssertValid()
	client.AssertDatabaseHas("scholarship_awards", db.Values{"id": first.ID, "status": "approved", "amount": 100000})
	client.AssertDatabaseHas("scholarship_awards", db.Values{"user_id": a.other.ID, "status": "returned"})
	client.AssertDatabaseHas("invoice_lines", db.Values{"scholarship_award_id": first.ID, "kind": "discount", "amount": -60000})
	client.AssertDatabaseHas("invoice_lines", db.Values{"scholarship_award_id": first.ID, "kind": "discount", "amount": -40000})
	if got := balance(t, client, a.student.ID); got != 50000 {
		t.Fatalf("balance = %d, want 50000 after the tuition waiver", got)
	}
	if s := statement(t, client, a.ledgerFixture); s.Discounts != 100000 || s.DueNow != 30000 {
		t.Fatalf("discounts %d, due now %d; want 100000 and 30000", s.Discounts, s.DueNow)
	}
	client.ActingAs(&a.bursar).PostJSON(decision, map[string]any{"approve": []int64{}}).AssertInvalid("approve")

	theirs := client.ActingAs(&otherDean).Get(a.path()).AssertInertia("Money/Scholarship")
	if got := theirs.Prop[[]any]("awards"); len(got) != 0 {
		t.Fatalf("another faculty's dean sees %d recipients, want none", len(got))
	}
	client.ActingAs(&otherDean).Get(a.path() + "/nominations/" + itoa(nomination.ID)).AssertNotFound()
	if got := client.ActingAs(&a.dean).Get(a.path()).Prop[[]any]("awards"); len(got) != 2 {
		t.Fatalf("the nominating dean sees %d awards, want 2", len(got))
	}
}

func TestRevokingAnAwardChargesItsDiscountBack(t *testing.T) {
	client := tests.New(t)
	a := tuitionWaiver(t, client, nil)

	client.ActingAs(&a.bursar).PostJSON(a.path()+"/nominations", map[string]any{"students": []int64{a.student.ID}}).AssertValid()
	award, err := model.Query[models.ScholarshipAward]().WhereEq("user_id", a.student.ID).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&a.bursar).PostJSON(a.path()+"/nominations/"+itoa(*award.ScholarshipNominationID)+"/decision", map[string]any{"approve": []int64{award.ID}}).AssertValid()

	revoke := a.path() + "/awards/" + itoa(award.ID)
	client.ActingAs(&a.dean).DeleteJSON(revoke, map[string]any{"reason": "CGPA fell"}).AssertForbidden()
	client.ActingAs(&a.bursar).DeleteJSON(revoke, map[string]any{"reason": ""}).AssertInvalid("reason")
	client.ActingAs(&a.bursar).DeleteJSON(revoke, map[string]any{"reason": "CGPA fell below the renewal rule"}).AssertValid()

	client.AssertDatabaseHas("scholarship_awards", db.Values{"id": award.ID, "status": "revoked"})
	if got := balance(t, client, a.student.ID); got != 150000 {
		t.Fatalf("balance = %d, want 150000 once revoked", got)
	}
	if s := statement(t, client, a.ledgerFixture); s.Discounts != 0 || s.Total != 150000 {
		t.Fatalf("discounts %d, total %d; want 0 and 150000", s.Discounts, s.Total)
	}
	client.ActingAs(&a.bursar).DeleteJSON(revoke, map[string]any{"reason": "Again"}).AssertForbidden()

	page := client.ActingAs(&a.bursar).Get(a.path()).AssertInertia("Money/Scholarship")
	if used := page.Prop[map[string]any]("budget")["used"]; used != float64(0) {
		t.Fatalf("budget used = %v, want 0 after the revocation", used)
	}
	client.ActingAs(&a.bursar).PostJSON(a.path()+"/nominations", map[string]any{"students": []int64{a.student.ID}}).AssertValid()
}

func TestOnlyMatchingStudentsOfAnApprovedSchemeCanBeNominated(t *testing.T) {
	client := tests.New(t)
	a := tuitionWaiver(t, client, []models.SchemeRule{{Field: "level", Op: "gte", Value: "300"}})

	client.ActingAs(&a.dean).PostJSON(a.path()+"/nominations", map[string]any{"students": []int64{a.student.ID}}).AssertInvalid("students")
	client.AssertDatabaseMissing("scholarship_nominations", db.Values{"scholarship_scheme_id": a.scheme.ID})

	hod, _ := staffWith(t, client, "head_of_department", models.ScopeDepartment, &a.programme.DepartmentID)
	client.ActingAs(&hod).Get(a.path() + "/nominations/create").AssertForbidden()

	if err := model.Update(client.Context(), &a.scheme, db.Values{"status": models.SchemeDraft}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&a.dean).Get(a.path() + "/nominations/create").AssertForbidden()
}
