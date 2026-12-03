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
	CourseIDs []int64           `json:"course_ids"`
	Level     int16             `json:"level"`
	Semester  int16             `json:"semester"`
	Kind      models.CourseKind `json:"kind"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CourseIDs, rule.Required, rule.Max(30), rule.Each(rule.Distinct, model.Exists[models.Course]())),
		rule.Field(&f.Level, rule.Required),
		rule.Field(&f.Semester, rule.Required, rule.Between[int16](1, 3)),
		rule.Field(&f.Kind, rule.Required, rule.In(models.CourseCore, models.CourseElective)),
	)
}

// Store places one or more courses in a curriculum at a level and semester.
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
	courses, err := model.Query[models.Course]().WhereIn("id", form.CourseIDs).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for _, course := range courses {
		if !curricula.Offers(department, course) {
			return web.Invalid("course_ids", course.Code+" belongs to another department, which doesn't share it.")
		}
	}
	listed, err := model.Query[models.CurriculumCourse]().With("course").WhereEq("curriculum_id", curriculum.ID).WhereIn("course_id", form.CourseIDs).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(listed) > 0 && listed[0].Course != nil {
		return web.Invalid("course_ids", listed[0].Course.Code+" is already in the curriculum.")
	}

	err = curricula.Change(r, curriculum, department, func(tx *web.Request) error {
		for _, id := range form.CourseIDs {
			entry := models.CurriculumCourse{CurriculumID: curriculum.ID, CourseID: id, Level: form.Level, Semester: form.Semester, Kind: form.Kind}
			if err := model.Create(tx, &entry); err != nil {
				return err
			}
			if err := audit.Record(tx, audit.Entry{Action: "curriculum.course_added", Subject: &audit.Subject{Type: "curriculum", ID: curriculum.ID}, After: entry}); err != nil {
				return err
			}
		}

		return nil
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
