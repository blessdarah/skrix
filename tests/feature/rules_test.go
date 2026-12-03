package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/models"
	"app/tests"
)

func academicRules(overrides map[string]any) map[string]any {
	values := map[string]any{
		"ca_weight": 40, "exam_weight": 60, "pass_mark": 50,
		"compensation_enabled": true, "compensation_min_mark": 35, "compensation_min_gpa": "2.00",
		"probation_cgpa": "1.50", "resit_cap_letter": "c", "attendance_threshold": 75,
		"min_credits": 18, "max_credits": 36,
		"bands": []map[string]any{
			{"letter": "A", "min_mark": 70, "max_mark": 100, "points": "4.00", "passing": true},
			{"letter": "C", "min_mark": 50, "max_mark": 69, "points": "2.00", "passing": true},
			{"letter": "F", "min_mark": 0, "max_mark": 49, "points": "0.00", "passing": false},
		},
	}
	for k, v := range overrides {
		values[k] = v
	}

	return values
}

func TestTheRegistrarSetsTheGradingRules(t *testing.T) {
	client := tests.New(t)
	registrar, _ := staffWith(t, client, "registrar", models.ScopeUniversity, nil)

	client.ActingAs(&registrar).Get("/staff/academics/rules/grade-scale").AssertOK().AssertInertia("Academics/GradeScale")
	page := client.ActingAs(&registrar).Get("/staff/academics/rules").AssertInertia("Academics/Rules").AssertProp("canEdit", true)
	if bands := page.Prop[[]any]("bands"); len(bands) != 8 {
		t.Errorf("want the 8 default bands, got %d", len(bands))
	}

	client.ActingAs(&registrar).PutJSON("/staff/academics/rules", academicRules(nil)).AssertValid().AssertFlash("status", "rulesSaved")
	client.AssertDatabaseHas("academic_rules", db.Values{"ca_weight": 40, "exam_weight": 60, "resit_cap_letter": "C"})
	client.AssertDatabaseHas("grade_bands", db.Values{"letter": "C", "min_mark": 50, "max_mark": 69})
	client.AssertDatabaseMissing("grade_bands", db.Values{"letter": "B+"})
	client.AssertDatabaseHas("audit_events", db.Values{"action": "academic_rules.updated", "actor_id": registrar.ID})
}

func TestGradingRulesMustAddUp(t *testing.T) {
	client := tests.New(t)
	registrar, _ := staffWith(t, client, "registrar", models.ScopeUniversity, nil)
	gap := []map[string]any{
		{"letter": "A", "min_mark": 70, "max_mark": 100, "points": "4.00", "passing": true},
		{"letter": "C", "min_mark": 50, "max_mark": 65, "points": "2.00", "passing": true},
		{"letter": "F", "min_mark": 0, "max_mark": 49, "points": "0.00", "passing": false},
	}

	client.ActingAs(&registrar).PutJSON("/staff/academics/rules", academicRules(map[string]any{"exam_weight": 70})).AssertInvalid("exam_weight")
	client.ActingAs(&registrar).PutJSON("/staff/academics/rules", academicRules(map[string]any{"bands": gap})).AssertInvalid("bands")
	client.ActingAs(&registrar).PutJSON("/staff/academics/rules", academicRules(map[string]any{"resit_cap_letter": "B"})).AssertInvalid("resit_cap_letter")
	client.ActingAs(&registrar).PutJSON("/staff/academics/rules", academicRules(map[string]any{"probation_cgpa": "5.00"})).AssertInvalid("probation_cgpa")
}

func TestDepartmentsReadTheRulesButCannotChangeThem(t *testing.T) {
	client := tests.New(t)
	hod, _ := staffWith(t, client, "head_of_department", models.ScopeDepartment, new(int64(1)))

	client.ActingAs(&hod).Get("/staff/academics/rules").AssertOK().AssertProp("canEdit", false)
	client.ActingAs(&hod).PutJSON("/staff/academics/rules", academicRules(nil)).AssertForbidden()
	client.ActingAs(&hod).Get("/staff/academics/rules/grade-scale").AssertForbidden()
}
