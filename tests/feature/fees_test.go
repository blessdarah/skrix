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

type feeFixture struct {
	structure  models.FeeStructure
	programme  models.Programme
	bursar, vc models.User
	path       string
}

func draftFeeStructure(t *testing.T, client *laraveltest.Client) feeFixture {
	t.Helper()

	bursar, _ := staffWith(t, client, "bursar", models.ScopeUniversity, nil)
	vc, _ := staffWith(t, client, "vice_chancellor", models.ScopeUniversity, nil)
	programme := client.Create(factories.Programme)
	year := client.Create(factories.AcademicYear)

	client.ActingAs(&bursar).PostJSON("/staff/money/fee-structures", map[string]any{
		"academic_year_id": year.ID, "code": "fs-ug", "name": "Faculty of Science · Undergraduate", "template": true,
	}).AssertValid()
	structure, err := model.Query[models.FeeStructure]().WhereEq("code", "FS-UG").Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return feeFixture{structure, programme, bursar, vc, "/staff/money/fee-structures/" + itoa(structure.ID)}
}

func feeDraft(f feeFixture, overrides map[string]any) map[string]any {
	values := map[string]any{
		"name": f.structure.Name,
		"items": []map[string]any{
			{"name": "Registration", "amount_national": 50000, "amount_cemac": 50000, "amount_international": 75000},
			{"name": "Tuition", "amount_national": 100000, "amount_cemac": 150000, "amount_international": 350000},
			{"name": "Hall fee", "amount_national": 120000, "amount_cemac": 120000, "amount_international": 180000, "optional": true},
		},
		"instalments": []map[string]any{
			{"name": "First instalment", "share": 60, "due_on": "2026-10-31"},
			{"name": "Second instalment", "share": 40, "due_on": "2027-02-28"},
		},
		"coverages":          []map[string]any{{"programme_id": f.programme.ID, "level": 200}, {"programme_id": f.programme.ID, "level": 300}},
		"penalty_amount":     10000,
		"penalty_kind":       "flat",
		"penalty_after_days": 15,
		"penalty_per":        "instalment",
		"hold_grace_days":    15,
		"hold_min_balance":   5000,
		"hold_blocks":        []string{"registration", "results"},
	}
	for k, v := range overrides {
		values[k] = v
	}

	return values
}

func feeStatus(t *testing.T, client *laraveltest.Client, f feeFixture) models.FeeStructure {
	t.Helper()

	fresh, err := model.Find[models.FeeStructure](client.Context(), f.structure.ID)
	if err != nil {
		t.Fatal(err)
	}

	return fresh
}

func TestTheBursarDraftsAFeeStructureAndTheVCApprovesIt(t *testing.T) {
	client := tests.New(t)
	f := draftFeeStructure(t, client)
	client.AssertDatabaseHas("fee_items", db.Values{"fee_structure_id": f.structure.ID, "name": "Tuition", "amount_national": 100000})

	client.ActingAs(&f.bursar).Get(f.path).AssertInertia("Money/FeeStructure").AssertProp("canEdit", true)
	client.ActingAs(&f.bursar).PutJSON(f.path, feeDraft(f, nil)).AssertValid().AssertFlash("status", "feeStructureSaved")
	client.AssertDatabaseHas("fee_coverages", db.Values{"fee_structure_id": f.structure.ID, "programme_id": f.programme.ID, "level": 300})
	client.AssertDatabaseHas("fee_items", db.Values{"fee_structure_id": f.structure.ID, "name": "Hall fee", "optional": true})

	page := client.ActingAs(&f.bursar).Get(f.path)
	if required := page.Prop[map[string]any]("required"); required["national"] != float64(150000) {
		t.Errorf("required national = %v, want 150000 without the optional hall fee", required["national"])
	}

	client.ActingAs(&f.vc).PostJSON(f.path+"/submission", map[string]any{"invoices_on": "2026-10-01"}).AssertForbidden()
	client.ActingAs(&f.bursar).PostJSON(f.path+"/submission", map[string]any{"invoices_on": "2026-10-01", "comment": "Same tuition as last year."}).
		AssertFlash("status", "submitted")
	fresh := feeStatus(t, client, f)
	if fresh.Status != models.FeeStructureSubmitted || fresh.ApprovalRequestID == nil {
		t.Fatalf("want submitted with a request, got %+v", fresh)
	}
	client.ActingAs(&f.bursar).PutJSON(f.path, feeDraft(f, nil)).AssertForbidden()

	request := "/staff/inbox/" + itoa(*fresh.ApprovalRequestID)
	client.ActingAs(&f.bursar).Post(request+"/approval", nil).AssertNotFound()
	client.ActingAs(&f.vc).Post(request+"/approval", nil).AssertRedirect("/staff/inbox")
	if got := feeStatus(t, client, f).Status; got != models.FeeStructureApproved {
		t.Fatalf("status = %s, want approved", got)
	}
	client.ActingAs(&f.bursar).Delete(f.path).AssertForbidden()
	client.AssertDatabaseHas("audit_events", db.Values{"action": "fee_structure.updated", "actor_id": f.bursar.ID})
}

func TestAFeeStructureMustAddUpBeforeItIsSubmitted(t *testing.T) {
	client := tests.New(t)
	f := draftFeeStructure(t, client)

	client.ActingAs(&f.bursar).PutJSON(f.path, feeDraft(f, map[string]any{
		"instalments": []map[string]any{{"name": "First", "share": 60, "due_on": "2026-10-31"}, {"name": "Second", "share": 30, "due_on": "2027-02-28"}},
	})).AssertValid()
	client.ActingAs(&f.bursar).PostJSON(f.path+"/submission", map[string]any{"invoices_on": "2026-10-01"}).AssertInvalid("structure")

	other := client.Create(factories.FeeStructure, func(s *models.FeeStructure) {
		s.AcademicYearID, s.CreatedByID, s.Name = f.structure.AcademicYearID, f.bursar.ID, "Field programmes"
	})
	if err := model.Create(client.Context(), &models.FeeCoverage{FeeStructureID: other.ID, ProgrammeID: f.programme.ID, Level: 300}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&f.bursar).PutJSON(f.path, feeDraft(f, nil)).AssertValid()
	page := client.ActingAs(&f.bursar).Get(f.path)
	if problems := page.Prop[[]any]("problems"); len(problems) != 1 {
		t.Fatalf("want the overlap with Field programmes, got %v", problems)
	}
	client.ActingAs(&f.bursar).PostJSON(f.path+"/submission", map[string]any{"invoices_on": "2026-10-01"}).AssertInvalid("structure")
	if got := feeStatus(t, client, f).Status; got != models.FeeStructureDraft {
		t.Errorf("status = %s, want draft", got)
	}
}

func TestFeeStructureInputIsChecked(t *testing.T) {
	client := tests.New(t)
	f := draftFeeStructure(t, client)

	client.ActingAs(&f.bursar).PutJSON(f.path, feeDraft(f, map[string]any{
		"coverages": []map[string]any{{"programme_id": f.programme.ID, "level": 100}},
	})).AssertInvalid("coverages")
	client.ActingAs(&f.bursar).PutJSON(f.path, feeDraft(f, map[string]any{"hold_blocks": []string{"library"}})).AssertInvalid("hold_blocks.0")
	client.ActingAs(&f.bursar).PutJSON(f.path, feeDraft(f, map[string]any{
		"items": []map[string]any{{"name": "Tuition", "amount_national": -1, "amount_cemac": 0, "amount_international": 0}},
	})).AssertInvalid("items")
	client.ActingAs(&f.bursar).PutJSON(f.path, feeDraft(f, map[string]any{"penalty_kind": "percent", "penalty_amount": 150})).AssertInvalid("penalty_amount")
	client.ActingAs(&f.bursar).PostJSON("/staff/money/fee-structures", map[string]any{
		"academic_year_id": f.structure.AcademicYearID, "code": "FS-UG", "name": "Again",
	}).AssertInvalid("code")
}

func TestDeansReadTheirFacultysFeesAndOthersCannotSetThem(t *testing.T) {
	client := tests.New(t)
	f := draftFeeStructure(t, client)
	faculty := client.Create(factories.Faculty)
	dean, _ := staffWith(t, client, "dean", models.ScopeFaculty, &faculty.ID)
	registrar, _ := staffWith(t, client, "registrar", models.ScopeUniversity, nil)
	hod, _ := staffWith(t, client, "head_of_department", models.ScopeDepartment, new(int64(1)))

	client.ActingAs(&dean).Get(f.path).AssertNotFound()
	client.ActingAs(&f.bursar).PutJSON(f.path, feeDraft(f, map[string]any{"faculty_id": faculty.ID})).AssertValid()
	client.ActingAs(&dean).Get(f.path).AssertOK().AssertProp("canEdit", false)
	client.ActingAs(&dean).PutJSON(f.path, feeDraft(f, nil)).AssertForbidden()

	client.ActingAs(&registrar).Get("/staff/money/fee-structures").AssertOK().AssertProp("canEdit", false)
	client.ActingAs(&registrar).PostJSON("/staff/money/fee-structures", map[string]any{
		"academic_year_id": f.structure.AcademicYearID, "code": "X", "name": "X",
	}).AssertForbidden()
	client.ActingAs(&hod).Get("/staff/money/fee-structures").AssertForbidden()
}

func TestLastYearsStructuresBecomeThisYearsDrafts(t *testing.T) {
	client := tests.New(t)
	f := draftFeeStructure(t, client)
	client.ActingAs(&f.bursar).PutJSON(f.path, feeDraft(f, nil)).AssertValid()
	from := feeStatus(t, client, f)
	year, err := model.Find[models.AcademicYear](client.Context(), from.AcademicYearID)
	if err != nil {
		t.Fatal(err)
	}
	next := client.Create(factories.AcademicYear, func(y *models.AcademicYear) {
		y.StartsOn, y.EndsOn = year.StartsOn.AddYears(1), year.EndsOn.AddYears(1)
	})

	client.ActingAs(&f.bursar).PostJSON("/staff/money/fee-structure-copies", map[string]any{
		"from_year_id": year.ID, "to_year_id": next.ID, "raise": 5,
	}).AssertRedirect("/staff/money/fee-structures?year=" + itoa(next.ID))
	copied, err := model.Query[models.FeeStructure]().WhereEq("academic_year_id", next.ID).WhereEq("code", "FS-UG").Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if copied.Status != models.FeeStructureDraft || copied.CopiedFromID == nil || *copied.CopiedFromID != from.ID {
		t.Errorf("want a draft copied from %d, got %+v", from.ID, copied)
	}
	client.AssertDatabaseHas("fee_items", db.Values{"fee_structure_id": copied.ID, "name": "Tuition", "amount_national": 105000})
	client.AssertDatabaseHas("fee_instalments", db.Values{"fee_structure_id": copied.ID, "due_on": "2027-10-31"})
	client.AssertDatabaseHas("fee_coverages", db.Values{"fee_structure_id": copied.ID, "programme_id": f.programme.ID, "level": 200})

	client.ActingAs(&f.bursar).PostJSON("/staff/money/fee-structure-copies", map[string]any{
		"from_year_id": year.ID, "to_year_id": next.ID,
	})
	if count, _ := model.Query[models.FeeStructure]().WhereEq("academic_year_id", next.ID).Count(client.Context()); count != 1 {
		t.Errorf("copying twice made %d structures, want 1", count)
	}
}

func TestTheFeeListShowsProgrammeLevelsNoStructureCovers(t *testing.T) {
	client := tests.New(t)
	f := draftFeeStructure(t, client)
	client.ActingAs(&f.bursar).PutJSON(f.path, feeDraft(f, nil)).AssertValid()

	page := client.ActingAs(&f.bursar).Get("/staff/money/fee-structures?year="+itoa(f.structure.AcademicYearID)).
		AssertInertia("Money/FeeStructures").AssertProp("canEdit", true)
	if rows := page.Prop[[]any]("structures"); len(rows) != 1 {
		t.Fatalf("want one structure, got %d", len(rows))
	}
	uncovered := page.Prop[[]any]("uncovered")
	found := false
	for _, u := range uncovered {
		gap := u.(map[string]any)
		if gap["programme_id"] == float64(f.programme.ID) {
			if gap["level"] != float64(400) {
				t.Errorf("uncovered level = %v, want 400", gap["level"])
			}
			found = true
		}
	}
	if !found {
		t.Errorf("want L400 of %s uncovered, got %v", f.programme.Name, uncovered)
	}
}

func TestADraftCanBeDiscarded(t *testing.T) {
	client := tests.New(t)
	f := draftFeeStructure(t, client)

	client.ActingAs(&f.bursar).Delete(f.path).AssertRedirect("/staff/money/fee-structures?year=" + itoa(f.structure.AcademicYearID))
	client.AssertDatabaseMissing("fee_structures", db.Values{"id": f.structure.ID})
	client.AssertDatabaseMissing("fee_items", db.Values{"fee_structure_id": f.structure.ID})
}
