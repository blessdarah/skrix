package courses

import (
	"errors"
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/audit"
	"app/catalogue"
	"app/models"
)

type Filters struct {
	Search       string `json:"search"`
	DepartmentID int64  `json:"department_id"`
}

type option struct {
	ID    int64  `json:"id"`
	Code  string `json:"code"`
	Title string `json:"title"`
}

type person struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// Index is the course bank, filtered by search and department, with what the
// person may change.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, access.Can(r, models.Foundation, models.View)); err != nil {
		return web.Fail(err)
	}

	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Course]().With("department", "coordinator", "prerequisites").OrderBy("code")
	if filters.Search != "" {
		query = query.WhereGroup(func(q *model.Builder[models.Course]) *model.Builder[models.Course] {
			return q.WhereLike("code", "%"+filters.Search+"%", false).OrWhereLike("title", "%"+filters.Search+"%", false)
		})
	}
	if filters.DepartmentID != 0 {
		query = query.WhereEq("department_id", filters.DepartmentID)
	}
	courses, err := query.Paginate(r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}

	ids := make([]int64, 0, len(courses.Items()))
	for _, c := range courses.Items() {
		ids = append(ids, c.ID)
	}
	equivalents, err := catalogue.Equivalents(r, ids)
	if err != nil {
		return web.Fail(err)
	}

	usedIn, err := catalogue.UsedIn(r, ids)
	if err != nil {
		return web.Fail(err)
	}

	glance, err := catalogue.Summarise(r)
	if err != nil {
		return web.Fail(err)
	}

	props, err := formProps(r)
	if err != nil {
		return web.Fail(err)
	}
	props["courses"], props["equivalents"], props["usedIn"], props["filters"] = courses, equivalents, usedIn, filters
	props["glance"] = glance

	return inertia.Render("Academics/Courses", props)
}

// Show is a course's record: its facts, prerequisites, the programmes that
// use it and its history.
func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, access.Can(r, models.Foundation, models.View)); err != nil {
		return web.Fail(err)
	}
	course, err := model.Query[models.Course]().With("department.faculty", "coordinator", "prerequisites").
		WhereEq("id", r.PathValue("course")).Sole(r)
	if err != nil {
		return web.Fail(err)
	}

	equivalents, err := catalogue.Equivalents(r, []int64{course.ID})
	if err != nil {
		return web.Fail(err)
	}
	related := equivalents[course.ID]
	for _, p := range course.Prerequisites {
		related = append(related, p.RequiredCourseID)
	}
	linked := []models.Course{}
	if len(related) > 0 {
		if linked, err = model.Query[models.Course]().WhereIn("id", related).OrderBy("code").Get(r); err != nil {
			return web.Fail(err)
		}
	}

	placements, err := catalogue.Placements(r, course.ID)
	if err != nil {
		return web.Fail(err)
	}
	rules, err := models.CurrentAcademicRules(r)
	if err != nil {
		return web.Fail(err)
	}
	history, err := audit.Trail(r, audit.Subject{Type: "course", ID: course.ID}, 50)
	if err != nil {
		return web.Fail(err)
	}

	props, err := formProps(r)
	if err != nil {
		return web.Fail(err)
	}
	props["course"], props["equivalents"], props["linked"] = course, equivalents, linked
	props["placements"], props["history"] = placements, history
	props["assessment"] = map[string]int16{"ca": rules.CAWeight, "exam": rules.ExamWeight}

	return inertia.Render("Academics/Course", props)
}

// formProps is what the course drawer needs: departments, which of them the
// person may change, every course to pick from and who may coordinate.
func formProps(r *web.Request) (inertia.Props, error) {
	departments, editable, err := departmentsFor(r)
	if err != nil {
		return nil, err
	}

	all, err := model.Query[models.Course]().OrderBy("code").Limit(2000).Get(r)
	if err != nil {
		return nil, err
	}
	options := make([]option, len(all))
	for i, c := range all {
		options[i] = option{c.ID, c.Code, c.Title}
	}

	people := []person{}
	if len(editable) > 0 {
		users, err := model.Query[models.User]().WhereEq("status", models.UserActive).OrderBy("name").Limit(500).Get(r)
		if err != nil {
			return nil, err
		}
		for _, u := range users {
			people = append(people, person{u.ID, u.Name})
		}
	}

	return inertia.Props{"departments": departments, "editable": editable, "options": options, "people": people}, nil
}

// departmentsFor lists every department, and the ones whose courses the
// active role may change.
func departmentsFor(r *web.Request) ([]models.Department, []int64, error) {
	departments, err := model.Query[models.Department]().OrderBy("code").Get(r)
	if err != nil {
		return nil, nil, err
	}

	editable := []int64{}
	for _, d := range departments {
		ok, err := auth.Can(r, access.CanInDepartment(r, models.Foundation, models.Enter, d))
		if err != nil {
			return nil, nil, err
		}
		if ok {
			editable = append(editable, d.ID)
		}
	}

	return departments, editable, nil
}

type Form struct {
	DepartmentID   int64                    `json:"department_id"`
	Code           string                   `json:"code" transform:"uppercase"`
	Title          string                   `json:"title"`
	TitleFr        *string                  `json:"title_fr"`
	Credits        int16                    `json:"credits"`
	LectureHours   int16                    `json:"lecture_hours"`
	TutorialHours  int16                    `json:"tutorial_hours"`
	PracticalHours int16                    `json:"practical_hours"`
	CoordinatorID  *int64                   `json:"coordinator_id"`
	Shared         bool                     `json:"shared"`
	Prerequisites  []catalogue.Prerequisite `json:"prerequisites"`
	Equivalents    []int64                  `json:"equivalents"`
}

func (Form) Authorize(r *web.Request) error {
	return auth.Authorize(r, access.Can(r, models.Foundation, models.Enter))
}

func (f *Form) Rules(r *web.Request) (validation.Rules, error) {
	unique := model.Unique[models.Course]("code")
	if id := r.PathValue("course"); id != "" {
		unique = unique.Ignore(id)
	}

	return validation.For(f,
		rule.Field(&f.DepartmentID, rule.Required, model.Exists[models.Department]()),
		rule.Field(&f.Code, rule.Required, rule.Max(20), rule.AlphaDash, unique),
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.TitleFr, rule.Max(255)),
		rule.Field(&f.Credits, rule.Required, rule.Between[int16](1, 30)),
		rule.Field(&f.LectureHours, rule.Between[int16](0, 999)),
		rule.Field(&f.TutorialHours, rule.Between[int16](0, 999)),
		rule.Field(&f.PracticalHours, rule.Between[int16](0, 999)),
		rule.Field(&f.CoordinatorID, model.Exists[models.User]().Where("status", models.UserActive)),
		rule.Field(&f.Prerequisites, rule.Max(20)),
		rule.Field(&f.Equivalents, rule.Max(20)),
	), nil
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	course := models.Course{}
	return save(r, form, &course, "course.created")
}

func Update(r *web.Request) *web.Response {
	course, err := model.FromRoute[models.Course](r, "course")
	if err != nil {
		return web.Fail(err)
	}
	if err := mayChange(r, course.DepartmentID); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	return save(r, form, &course, "course.updated")
}

func save(r *web.Request, form Form, course *models.Course, action string) *web.Response {
	if err := mayChange(r, form.DepartmentID); err != nil {
		return web.Fail(err)
	}
	if res := checkLinks(r, form, course.ID); res != nil {
		return res
	}

	before := *course
	course.DepartmentID, course.Code, course.Title, course.TitleFr = form.DepartmentID, form.Code, form.Title, form.TitleFr
	course.Credits, course.LectureHours, course.TutorialHours, course.PracticalHours = form.Credits, form.LectureHours, form.TutorialHours, form.PracticalHours
	course.CoordinatorID, course.Shared = form.CoordinatorID, form.Shared

	err := catalogue.Save(r, course, form.Prerequisites, form.Equivalents)
	if errors.Is(err, catalogue.ErrPrerequisiteLoop) {
		return web.Invalid("prerequisites", "These prerequisites lead back to this course.")
	}
	if err != nil {
		return web.Fail(err)
	}

	entry := audit.Entry{Action: action, Subject: &audit.Subject{Type: "course", ID: course.ID}, After: *course}
	if before.ID != 0 {
		entry.Before = before
	}
	if err := audit.Record(r, entry); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func mayChange(r *web.Request, departmentID int64) error {
	department, err := model.Find[models.Department](r, departmentID)
	if err != nil {
		return err
	}

	return auth.Authorize(r, access.CanInDepartment(r, models.Foundation, models.Enter, department))
}

// checkLinks makes sure every prerequisite and equivalent is another course
// in the bank.
func checkLinks(r *web.Request, form Form, self int64) *web.Response {
	ids := make([]int64, 0, len(form.Prerequisites)+len(form.Equivalents))
	for _, p := range form.Prerequisites {
		if p.CourseID == self {
			return web.Invalid("prerequisites", "A course can't require itself.")
		}
		ids = append(ids, p.CourseID)
	}
	ids = append(ids, form.Equivalents...)
	if len(ids) == 0 {
		return nil
	}

	found, err := model.Query[models.Course]().WhereIn("id", ids).Pluck[int64](r, "id")
	if err != nil {
		return web.Fail(err)
	}
	known := map[int64]bool{}
	for _, id := range found {
		known[id] = true
	}
	for _, id := range ids {
		if !known[id] {
			return web.Invalid("prerequisites", fmt.Sprintf("Course %d isn't in the course bank.", id))
		}
	}

	return nil
}
