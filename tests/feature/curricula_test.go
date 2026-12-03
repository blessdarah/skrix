package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/events"
	"app/listeners"
	"app/models"
	"app/tests"
)

func TestHeadsOfDepartmentRunTheirOwnProgrammes(t *testing.T) {
	client := tests.New(t)
	department := client.Create(factories.Department)
	other := client.Create(factories.Department)
	hod, _ := staffWith(t, client, "head_of_department", models.ScopeDepartment, &department.ID)
	programme := map[string]any{"department_id": department.ID, "code": "bsc-csc", "name": "BSc Computer Science", "cycle": "licence", "duration_years": 3, "first_level": 200}

	client.ActingAs(&hod).PostJSON("/staff/academics/programmes", programme).AssertValid()
	client.AssertDatabaseHas("programmes", db.Values{"code": "BSC-CSC", "department_id": department.ID})

	programme["code"], programme["department_id"] = "BSC-PHY", other.ID
	client.ActingAs(&hod).PostJSON("/staff/academics/programmes", programme).AssertForbidden()

	created, err := model.Query[models.Programme]().WhereEq("code", "BSC-CSC").Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	options := "/staff/academics/programmes/" + itoa(created.ID) + "/options"
	client.ActingAs(&hod).PostJSON(options, map[string]any{"code": "se", "name": "Software Engineering"}).AssertValid()
	client.ActingAs(&hod).PostJSON(options, map[string]any{"code": "SE", "name": "Again"}).AssertInvalid("code")
	client.AssertDatabaseHas("programme_options", db.Values{"programme_id": created.ID, "code": "SE"})
}

type curriculumFixture struct {
	curriculum           models.Curriculum
	department           models.Department
	hod, dean, registrar models.User
	path                 string
}

func draftCurriculum(t *testing.T, client *laraveltest.Client) curriculumFixture {
	t.Helper()

	department := client.Create(factories.Department)
	hod, _ := staffWith(t, client, "head_of_department", models.ScopeDepartment, &department.ID)
	dean, _ := staffWith(t, client, "dean", models.ScopeFaculty, &department.FacultyID)
	registrar, _ := staffWith(t, client, "registrar", models.ScopeUniversity, nil)
	programme := client.Create(factories.Programme, func(p *models.Programme) { p.DepartmentID = department.ID })
	curriculum := client.Create(factories.Curriculum, func(c *models.Curriculum) { c.ProgrammeID, c.CreatedByID = programme.ID, hod.ID })

	return curriculumFixture{curriculum, department, hod, dean, registrar, "/staff/academics/curricula/" + itoa(curriculum.ID)}
}

func (c curriculumFixture) own(course *models.Course) { course.DepartmentID = c.department.ID }

func (c curriculumFixture) status(t *testing.T, client *laraveltest.Client) models.CurriculumStatus {
	t.Helper()

	fresh, err := model.Find[models.Curriculum](client.Context(), c.curriculum.ID)
	if err != nil {
		t.Fatal(err)
	}

	return fresh.Status
}

func TestEachIntakeHasOneCurriculum(t *testing.T) {
	client := tests.New(t)
	c := draftCurriculum(t, client)
	course := client.Create(factories.Course, c.own)
	client.ActingAs(&c.hod).PostJSON(c.path+"/courses", map[string]any{"course_ids": []int64{course.ID}, "level": 200, "semester": 1, "kind": "core"}).AssertValid()

	store := "/staff/academics/programmes/" + itoa(c.curriculum.ProgrammeID) + "/curricula"
	client.ActingAs(&c.hod).PostJSON(store, map[string]any{"intake_year": c.curriculum.IntakeYear}).AssertInvalid("intake_year")
	client.ActingAs(&c.hod).PostJSON(store, map[string]any{"intake_year": 2100, "copy_from_id": c.curriculum.ID}).AssertValid()

	copied, err := model.Query[models.Curriculum]().WhereEq("intake_year", 2100).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("curriculum_courses", db.Values{"curriculum_id": copied.ID, "course_id": course.ID, "level": 200})
	if copied.Status != models.CurriculumDraft {
		t.Errorf("a copy starts as a draft, got %s", copied.Status)
	}
}

func TestCurriculumCoursesFitTheProgramme(t *testing.T) {
	client := tests.New(t)
	c := draftCurriculum(t, client)
	course := client.Create(factories.Course, c.own)
	add := func(level int) map[string]any {
		return map[string]any{"course_ids": []int64{course.ID}, "level": level, "semester": 1, "kind": "core"}
	}

	client.ActingAs(&c.hod).PostJSON(c.path+"/courses", add(100)).AssertInvalid("level")
	client.ActingAs(&c.hod).PostJSON(c.path+"/courses", add(200)).AssertValid()
	client.ActingAs(&c.hod).PostJSON(c.path+"/courses", add(300)).AssertInvalid("course_ids")

	entry, err := model.Query[models.CurriculumCourse]().WhereEq("curriculum_id", c.curriculum.ID).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&c.hod).Delete("/staff/academics/curriculum-courses/" + itoa(entry.ID))
	client.AssertDatabaseMissing("curriculum_courses", db.Values{"id": entry.ID})
}

func TestCurriculaOutsideTheirCreditLimitsCannotBeSubmitted(t *testing.T) {
	client := tests.New(t)
	c := draftCurriculum(t, client)

	client.ActingAs(&c.hod).PostJSON(c.path+"/submission", nil).AssertInvalid("curriculum")

	course := client.Create(factories.Course, c.own, func(course *models.Course) { course.Credits = 6 })
	client.ActingAs(&c.hod).PostJSON(c.path+"/courses", map[string]any{"course_ids": []int64{course.ID}, "level": 200, "semester": 1, "kind": "core"})
	client.ActingAs(&c.hod).PutJSON(c.path+"/terms", map[string]any{"level": 200, "semester": 1, "min_credits": 18, "max_credits": 30}).AssertValid()

	if problems := client.ActingAs(&c.hod).Get(c.path).AssertInertia("Academics/Programme").Prop[[]string]("problems"); len(problems) != 1 {
		t.Errorf("want one credit problem, got %v", problems)
	}
	client.ActingAs(&c.hod).PostJSON(c.path+"/submission", nil).AssertInvalid("curriculum")
	if got := c.status(t, client); got != models.CurriculumDraft {
		t.Errorf("status = %s, want draft", got)
	}
}

func submittable(t *testing.T, client *laraveltest.Client, c curriculumFixture) {
	t.Helper()

	course := client.Create(factories.Course, c.own)
	client.ActingAs(&c.hod).PostJSON(c.path+"/courses", map[string]any{"course_ids": []int64{course.ID}, "level": 200, "semester": 1, "kind": "core"}).AssertValid()
}

func requestFor(t *testing.T, client *laraveltest.Client, c curriculumFixture) string {
	t.Helper()

	fresh, err := model.Find[models.Curriculum](client.Context(), c.curriculum.ID)
	if err != nil || fresh.ApprovalRequestID == nil {
		t.Fatalf("want an approval request, got %+v (%v)", fresh, err)
	}

	return "/staff/inbox/" + itoa(*fresh.ApprovalRequestID)
}

func TestACurriculumGoesFromDepartmentToPublication(t *testing.T) {
	client := tests.New(t)
	c := draftCurriculum(t, client)
	submittable(t, client, c)

	client.ActingAs(&c.dean).PostJSON(c.path+"/submission", nil).AssertForbidden()
	client.ActingAs(&c.hod).PostJSON(c.path+"/submission", map[string]any{"comment": "Ready for faculty board."}).AssertFlash("status", "submitted")
	if got := c.status(t, client); got != models.CurriculumSubmitted {
		t.Fatalf("status = %s, want submitted", got)
	}

	extra := client.Create(factories.Course, c.own)
	client.ActingAs(&c.hod).PostJSON(c.path+"/courses", map[string]any{"course_ids": []int64{extra.ID}, "level": 200, "semester": 2, "kind": "core"}).AssertForbidden()

	request := requestFor(t, client, c)
	client.ActingAs(&c.dean).Post(request+"/approval", nil).AssertRedirect("/staff/inbox")
	client.ActingAs(&c.registrar).Post(c.path+"/publication", nil).AssertForbidden()
	client.ActingAs(&c.registrar).Post(request+"/approval", nil).AssertRedirect("/staff/inbox")
	if got := c.status(t, client); got != models.CurriculumApproved {
		t.Fatalf("status = %s, want approved", got)
	}

	client.ActingAs(&c.registrar).Post(c.path+"/publication", nil).AssertFlash("status", "published")
	client.AssertDatabaseHas("curricula", db.Values{"id": c.curriculum.ID, "status": "published", "published_by_id": c.registrar.ID})
	client.AssertDatabaseHas("audit_events", db.Values{"action": "curriculum.published", "actor_id": c.registrar.ID})
}

func TestAReturnedCurriculumIsFixedAndSentAgain(t *testing.T) {
	client := tests.New(t)
	c := draftCurriculum(t, client)
	submittable(t, client, c)
	client.ActingAs(&c.hod).PostJSON(c.path+"/submission", nil)
	request := requestFor(t, client, c)

	client.ActingAs(&c.dean).PostJSON(request+"/return", map[string]any{"comment": "Add the ethics course."})
	if got := c.status(t, client); got != models.CurriculumReturned {
		t.Fatalf("status = %s, want returned", got)
	}
	page := client.ActingAs(&c.hod).Get(c.path).AssertProp("canSubmit", true)
	if history := page.Prop[[]map[string]any]("history"); len(history) < 2 || history[len(history)-1]["comment"] != "Add the ethics course." {
		t.Errorf("the return comment should show in the history, got %v", history)
	}

	submittable(t, client, c)
	client.ActingAs(&c.hod).PostJSON(c.path+"/submission", nil).AssertFlash("status", "submitted")
	if got := c.status(t, client); got != models.CurriculumSubmitted {
		t.Errorf("status = %s, want submitted again", got)
	}
	if again := requestFor(t, client, c); again != request {
		t.Errorf("a resubmission should reuse %s, got %s", request, again)
	}
}

func TestOnlySharedCoursesCrossDepartments(t *testing.T) {
	client := tests.New(t)
	c := draftCurriculum(t, client)
	private := client.Create(factories.Course)
	open := client.Create(factories.Course, func(course *models.Course) { course.Shared = true })
	add := func(course models.Course) map[string]any {
		return map[string]any{"course_ids": []int64{course.ID}, "level": 200, "semester": 1, "kind": "core"}
	}

	client.ActingAs(&c.hod).PostJSON(c.path+"/courses", add(private)).AssertInvalid("course_ids")
	client.ActingAs(&c.hod).PostJSON(c.path+"/courses", add(open)).AssertValid()
	if options := client.ActingAs(&c.hod).Get(c.path).Prop[[]map[string]any]("courses"); len(options) != 1 {
		t.Errorf("the picker should offer only the shared course, got %v", options)
	}

	if _, err := model.Query[models.Course]().WhereEq("id", open.ID).Update(client.Context(), db.Values{"shared": false}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&c.hod).PostJSON(c.path+"/submission", nil).AssertInvalid("curriculum")
}

func TestAStaleApprovalNeverReopensAPublishedCurriculum(t *testing.T) {
	client := tests.New(t)
	c := draftCurriculum(t, client)
	submittable(t, client, c)
	client.ActingAs(&c.hod).PostJSON(c.path+"/submission", nil)
	client.ActingAs(&c.hod).PostJSON(c.path+"/submission", nil).AssertForbidden()
	if n, err := model.Query[models.ApprovalRequest]().WhereEq("subject_id", c.curriculum.ID).Count(client.Context()); err != nil || n != 1 {
		t.Errorf("a second submit should not open another request, got %d (%v)", n, err)
	}

	request := requestFor(t, client, c)
	client.ActingAs(&c.dean).Post(request+"/approval", nil)
	client.ActingAs(&c.registrar).Post(request+"/approval", nil)
	client.ActingAs(&c.registrar).Post(c.path+"/publication", nil).AssertFlash("status", "published")

	if err := listeners.SyncCurriculum(client.Context(), events.ApprovalChanged{
		RequestID: 999999, SubjectType: models.CurriculumSubject, SubjectID: c.curriculum.ID, Status: models.ApprovalApproved,
	}); err != nil {
		t.Fatal(err)
	}
	if got := c.status(t, client); got != models.CurriculumPublished {
		t.Errorf("status = %s, want it to stay published", got)
	}
}

func TestStudentsStayOutOfTheStaffPortal(t *testing.T) {
	client := tests.New(t)
	c := draftCurriculum(t, client)
	student, _ := staffWith(t, client, "student", models.ScopeSelf, nil)

	client.ActingAs(&student).Get(c.path).AssertForbidden()
	client.ActingAs(&student).Get("/staff/academics/courses").AssertForbidden()
}

func TestWhoeverDraftedACurriculumCannotPublishIt(t *testing.T) {
	client := tests.New(t)
	registrar, _ := staffWith(t, client, "registrar", models.ScopeUniversity, nil)
	curriculum := client.Create(factories.Curriculum, func(c *models.Curriculum) {
		c.CreatedByID, c.Status = registrar.ID, models.CurriculumApproved
	})

	client.ActingAs(&registrar).Post("/staff/academics/curricula/"+itoa(curriculum.ID)+"/publication", nil).AssertForbidden()
	client.AssertDatabaseHas("curricula", db.Values{"id": curriculum.ID, "status": "approved"})
}

func TestAProgrammeOpensOnItsNewestCurriculum(t *testing.T) {
	client := tests.New(t)
	c := draftCurriculum(t, client)
	empty := client.Create(factories.Programme, func(p *models.Programme) { p.DepartmentID = c.department.ID })

	client.ActingAs(&c.hod).Get("/staff/academics/programmes/" + itoa(c.curriculum.ProgrammeID)).AssertRedirect(c.path)

	page := client.ActingAs(&c.hod).Get("/staff/academics/programmes/" + itoa(empty.ID)).AssertOK().AssertInertia("Academics/Programme")
	if page.Prop[any]("curriculum") != nil || page.Prop[bool]("canManage") != true {
		t.Errorf("a programme without curricula should open empty and let its HOD start one")
	}
}
