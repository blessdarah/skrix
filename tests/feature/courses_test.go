package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/catalogue"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func course(fields map[string]any) map[string]any {
	out := map[string]any{"code": "CSC401", "title": "Compilers", "credits": 6, "lecture_hours": 30}
	for k, v := range fields {
		out[k] = v
	}

	return out
}

func TestHeadsOfDepartmentKeepTheirOwnCourses(t *testing.T) {
	client := tests.New(t)
	department := client.Create(factories.Department)
	other := client.Create(factories.Department)
	hod, _ := staffWith(t, client, "head_of_department", models.ScopeDepartment, &department.ID)
	basics := client.Create(factories.Course, func(c *models.Course) { c.DepartmentID = department.ID })
	maths := client.Create(factories.Course)
	stats := client.Create(factories.Course)

	client.ActingAs(&hod).PostJSON("/staff/academics/courses", course(map[string]any{
		"department_id": department.ID,
		"prerequisites": []map[string]any{
			{"course_id": basics.ID, "alternative": 1},
			{"course_id": maths.ID, "alternative": 2},
			{"course_id": stats.ID, "alternative": 2},
		},
		"equivalents": []int64{maths.ID},
	})).AssertValid()

	compilers, err := model.Query[models.Course]().WhereEq("code", "CSC401").Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("course_prerequisites", db.Values{"course_id": compilers.ID, "required_course_id": stats.ID, "alternative": 2})
	client.AssertDatabaseHas("audit_events", db.Values{"action": "course.created", "actor_id": hod.ID})

	equivalents, err := catalogue.Equivalents(client.Context(), []int64{maths.ID})
	if err != nil || len(equivalents[maths.ID]) != 1 || equivalents[maths.ID][0] != compilers.ID {
		t.Errorf("an equivalence should read both ways, got %v (%v)", equivalents, err)
	}

	client.ActingAs(&hod).PostJSON("/staff/academics/courses", course(map[string]any{"code": "PHY101", "department_id": other.ID})).AssertForbidden()
	client.ActingAs(&hod).PutJSON("/staff/academics/courses/"+itoa(maths.ID), course(map[string]any{"code": maths.Code, "department_id": department.ID})).AssertForbidden()
}

func TestPrerequisitesCannotLoop(t *testing.T) {
	client := tests.New(t)
	registrar, _ := staffWith(t, client, "registrar", models.ScopeUniversity, nil)
	first := client.Create(factories.Course)
	second := client.Create(factories.Course)
	if err := catalogue.Save(client.Context(), &second, []catalogue.Prerequisite{{CourseID: first.ID, Alternative: 1}}, nil); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&registrar).PutJSON("/staff/academics/courses/"+itoa(first.ID), course(map[string]any{
		"code": first.Code, "department_id": first.DepartmentID,
		"prerequisites": []map[string]any{{"course_id": second.ID, "alternative": 1}},
	})).AssertInvalid("prerequisites")

	client.ActingAs(&registrar).PutJSON("/staff/academics/courses/"+itoa(first.ID), course(map[string]any{
		"code": first.Code, "department_id": first.DepartmentID,
		"prerequisites": []map[string]any{{"course_id": first.ID, "alternative": 1}},
	})).AssertInvalid("prerequisites")
}

func TestACourseLinksToAtMostTwentyCourses(t *testing.T) {
	client := tests.New(t)
	registrar, _ := staffWith(t, client, "registrar", models.ScopeUniversity, nil)
	existing := client.Create(factories.Course)
	ids := make([]int64, 21)
	for i := range ids {
		ids[i] = int64(i + 1)
	}

	client.ActingAs(&registrar).PutJSON("/staff/academics/courses/"+itoa(existing.ID), course(map[string]any{
		"code": existing.Code, "department_id": existing.DepartmentID, "equivalents": ids,
	})).AssertInvalid("equivalents")
}

func TestLecturersOnlyReadTheCourseBank(t *testing.T) {
	client := tests.New(t)
	lecturer, _ := staffWith(t, client, "course_coordinator", models.ScopeCourseOffering, new(int64(1)))
	existing := client.Create(factories.Course, func(c *models.Course) { c.Code, c.Title = "CSC999", "Quantum Computing" })
	client.Create(factories.Course)

	page := client.ActingAs(&lecturer).Get("/staff/academics/courses?search=quantum").AssertOK().AssertInertia("Academics/Courses")
	if rows := page.Prop[[]map[string]any]("courses.data"); len(rows) != 1 || rows[0]["code"] != existing.Code {
		t.Errorf("search should find only CSC999, got %v", rows)
	}
	if editable := page.Prop[[]any]("editable"); len(editable) != 0 {
		t.Errorf("a coordinator shouldn't edit any department, got %v", editable)
	}

	client.ActingAs(&lecturer).PostJSON("/staff/academics/courses", course(map[string]any{"department_id": existing.DepartmentID})).AssertForbidden()
}

func spreadsheet(rows ...string) webtest.File {
	return webtest.File{Field: "file", Name: "courses.csv", Content: []byte(strings.Join(rows, "\n"))}
}

func TestCourseImportsReportBadRowsAndSaveTheRest(t *testing.T) {
	client := tests.New(t)
	department := client.Create(factories.Department, func(d *models.Department) { d.Code = "CSC" })
	other := client.Create(factories.Department, func(d *models.Department) { d.Code = "PHY" })
	hod, _ := staffWith(t, client, "head_of_department", models.ScopeDepartment, &department.ID)
	client.Create(factories.Course, func(c *models.Course) { c.Code, c.DepartmentID = "PHY101", other.ID })

	file := spreadsheet(
		"code,title,title_fr,credits,lecture_hours,tutorial_hours,practical_hours,department",
		"csc101,Programming,Programmation,6,30,15,0,CSC",
		"CSC102,Logic,,4,,,,XYZ",
		"CSC101,Duplicate,,4,,,,CSC",
		"CSC103,Too heavy,,40,,,,CSC",
		"PHY102,Optics,,4,,,,PHY",
		"PHY101,Moved,,4,,,,CSC",
	)

	got := client.ActingAs(&hod).Upload("/staff/academics/course-import-checks", nil, file).AssertOK().JSON[catalogue.Report]()
	if got.Ready != 1 || len(got.Errors) != 5 {
		t.Fatalf("want 1 ready and 5 problems, got %+v", got)
	}
	if got.Rows != 6 {
		t.Errorf("want 6 rows read, got %d", got.Rows)
	}
	if first := got.Errors[0]; first.Row != 3 || !strings.Contains(first.Problem, "XYZ") || first.Column != "department" || first.Cells["code"] != "CSC102" {
		t.Errorf("first problem should be row 3's unknown department, with its cells, got %+v", first)
	}
	client.AssertDatabaseMissing("courses", db.Values{"code": "CSC101"})

	client.ActingAs(&hod).Upload("/staff/academics/course-imports", nil, file).AssertRedirect("/staff/academics/courses").AssertFlash("imported", 1)
	client.AssertDatabaseHas("courses", db.Values{"code": "CSC101", "title_fr": "Programmation", "department_id": department.ID})
	client.AssertDatabaseHas("courses", db.Values{"code": "PHY101", "department_id": other.ID})
	client.AssertDatabaseMissing("courses", db.Values{"code": "PHY102"})

	client.ActingAs(&hod).Upload("/staff/academics/course-import-checks", nil, spreadsheet("name,credits", "x,1")).AssertInvalid("file")
}

func TestACourseRecordShowsWhereItIsTaught(t *testing.T) {
	client := tests.New(t)
	c := draftCurriculum(t, client)
	basics := client.Create(factories.Course, c.own)
	algorithms := client.Create(factories.Course, c.own, func(course *models.Course) { course.Code = "CSC301" })
	client.ActingAs(&c.hod).PutJSON("/staff/academics/courses/"+itoa(algorithms.ID), course(map[string]any{
		"code": "CSC301", "department_id": c.department.ID,
		"prerequisites": []map[string]any{{"course_id": basics.ID, "alternative": 1}},
	})).AssertValid()
	client.ActingAs(&c.hod).PostJSON(c.path+"/courses", map[string]any{"course_ids": []int64{algorithms.ID}, "level": 200, "semester": 2, "kind": "core"}).AssertValid()

	page := client.ActingAs(&c.hod).Get("/staff/academics/courses/" + itoa(algorithms.ID)).AssertOK().AssertInertia("Academics/Course")
	if placements := page.Prop[[]map[string]any]("placements"); len(placements) != 1 || placements[0]["semester"] != float64(2) {
		t.Errorf("want the one placement in semester 2, got %v", placements)
	}
	if linked := page.Prop[[]map[string]any]("linked"); len(linked) != 1 || linked[0]["id"] != float64(basics.ID) {
		t.Errorf("want the prerequisite among the linked courses, got %v", linked)
	}
	if history := page.Prop[[]map[string]any]("history"); len(history) == 0 || history[0]["action"] != "course.updated" {
		t.Errorf("want the update first in the history, got %v", history)
	}

	list := client.ActingAs(&c.hod).Get("/staff/academics/courses").AssertOK()
	if used := list.Prop[map[string]any]("usedIn"); used[itoa(algorithms.ID)] != float64(1) || used[itoa(basics.ID)] != nil {
		t.Errorf("want CSC301 used in one programme and its prerequisite in none, got %v", used)
	}
}

func TestOnlyCourseEditorsOpenTheImportPage(t *testing.T) {
	client := tests.New(t)
	department := client.Create(factories.Department)
	hod, _ := staffWith(t, client, "head_of_department", models.ScopeDepartment, &department.ID)
	lecturer, _ := staffWith(t, client, "course_coordinator", models.ScopeCourseOffering, new(int64(1)))

	client.ActingAs(&hod).Get("/staff/academics/course-imports/create").AssertOK().AssertInertia("Academics/CourseImport")
	client.ActingAs(&lecturer).Get("/staff/academics/course-imports/create").AssertForbidden()
}
