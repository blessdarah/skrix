package curriculumcourses

import (
	"slices"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/curricula"
	"app/models"
)

type Form struct {
	CourseID int64             `json:"course_id"`
	Level    int16             `json:"level"`
	Semester int16             `json:"semester"`
	Kind     models.CourseKind `json:"kind"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CourseID, rule.Required, model.Exists[models.Course]()),
		rule.Field(&f.Level, rule.Required),
		rule.Field(&f.Semester, rule.Required, rule.Between[int16](1, 3)),
		rule.Field(&f.Kind, rule.Required, rule.In(models.CourseCore, models.CourseElective)),
	)
}

// Store places a course in a curriculum at a level and semester.
func Store(r *web.Request) *web.Response {
	curriculum, err := model.FromRoute[models.Curriculum](r, "curriculum")
	if err != nil {
		return web.Fail(err)
	}
	programme, department, err := curricula.Unit(r, curriculum)
	if err != nil {
		return web.Fail(err)
	}
	if err := curricula.MayEdit(r, curriculum, department); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if !slices.Contains(programme.Levels(), form.Level) {
		return web.Invalid("level", "This programme has no such level.")
	}
	course, err := model.Find[models.Course](r, form.CourseID)
	if err != nil {
		return web.Fail(err)
	}
	if !curricula.Offers(department, course) {
		return web.Invalid("course_id", "This course belongs to another department, which doesn't share it.")
	}
	if listed, err := model.Query[models.CurriculumCourse]().WhereEq("curriculum_id", curriculum.ID).WhereEq("course_id", form.CourseID).Exists(r); err != nil {
		return web.Fail(err)
	} else if listed {
		return web.Invalid("course_id", "This course is already in the curriculum.")
	}

	entry := models.CurriculumCourse{CurriculumID: curriculum.ID, CourseID: form.CourseID, Level: form.Level, Semester: form.Semester, Kind: form.Kind}
	err = curricula.Change(r, curriculum, department, func(tx *web.Request) error {
		if err := model.Create(tx, &entry); err != nil {
			return err
		}

		return audit.Record(tx, audit.Entry{Action: "curriculum.course_added", Subject: &audit.Subject{Type: "curriculum", ID: curriculum.ID}, After: entry})
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Destroy takes a course out of a curriculum that can still change.
func Destroy(r *web.Request) *web.Response {
	entry, err := model.FromRoute[models.CurriculumCourse](r, "entry")
	if err != nil {
		return web.Fail(err)
	}
	curriculum, err := model.Find[models.Curriculum](r, entry.CurriculumID)
	if err != nil {
		return web.Fail(err)
	}
	_, department, err := curricula.Unit(r, curriculum)
	if err != nil {
		return web.Fail(err)
	}
	if err := curricula.MayEdit(r, curriculum, department); err != nil {
		return web.Fail(err)
	}

	err = curricula.Change(r, curriculum, department, func(tx *web.Request) error {
		if err := model.Delete(tx, &entry); err != nil {
			return err
		}

		return audit.Record(tx, audit.Entry{Action: "curriculum.course_removed", Subject: &audit.Subject{Type: "curriculum", ID: curriculum.ID}, Before: entry})
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
