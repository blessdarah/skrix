package curriculumterms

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
	Level      int16 `json:"level"`
	Semester   int16 `json:"semester"`
	MinCredits int16 `json:"min_credits"`
	MaxCredits int16 `json:"max_credits"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Level, rule.Required),
		rule.Field(&f.Semester, rule.Required, rule.Between[int16](1, 3)),
		rule.Field(&f.MinCredits, rule.Between[int16](0, 99)),
		rule.Field(&f.MaxCredits, rule.Required, rule.Between[int16](1, 99), rule.GTE(&f.MinCredits)),
	)
}

// Update sets the credit limits of one level and semester.
func Update(r *web.Request) *web.Response {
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

	term := models.CurriculumTerm{CurriculumID: curriculum.ID, Level: form.Level, Semester: form.Semester, MinCredits: form.MinCredits, MaxCredits: form.MaxCredits}
	err = curricula.Change(r, curriculum, department, func(tx *web.Request) error {
		if _, err := model.Upsert(tx, []models.CurriculumTerm{term}, []string{"curriculum_id", "level", "semester"}, "min_credits", "max_credits"); err != nil {
			return err
		}

		return audit.Record(tx, audit.Entry{Action: "curriculum.credits_set", Subject: &audit.Subject{Type: "curriculum", ID: curriculum.ID}, After: term})
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
