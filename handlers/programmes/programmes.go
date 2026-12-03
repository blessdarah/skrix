package programmes

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/audit"
	"app/models"
)

type summary struct {
	ID                int64                   `json:"id"`
	ProgrammeID       int64                   `json:"programme_id"`
	ProgrammeOptionID *int64                  `json:"programme_option_id"`
	IntakeYear        int16                   `json:"intake_year"`
	Status            models.CurriculumStatus `json:"status"`
}

// Index lists programmes with their options and the curricula of each
// intake.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, access.Can(r, models.Foundation, models.View)); err != nil {
		return web.Fail(err)
	}

	programmes, err := model.Query[models.Programme]().With("department", "options").OrderBy("code").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	curricula, err := model.Query[models.Curriculum]().OrderByDesc("intake_year").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	summaries := make([]summary, len(curricula))
	for i, c := range curricula {
		summaries[i] = summary{c.ID, c.ProgrammeID, c.ProgrammeOptionID, c.IntakeYear, c.Status}
	}

	departments, err := model.Query[models.Department]().OrderBy("code").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	may, err := access.DepartmentCheck(r, models.Foundation, models.Enter)
	if err != nil {
		return web.Fail(err)
	}
	editable := []int64{}
	for _, d := range departments {
		if may(d) {
			editable = append(editable, d.ID)
		}
	}

	return inertia.Render("Academics/Programmes", inertia.Props{
		"programmes":  programmes,
		"curricula":   summaries,
		"departments": departments,
		"editable":    editable,
		"cycles":      models.Cycles,
	})
}

type Form struct {
	DepartmentID        int64        `json:"department_id"`
	Code                string       `json:"code" transform:"uppercase"`
	Name                string       `json:"name"`
	NameFr              *string      `json:"name_fr"`
	Cycle               models.Cycle `json:"cycle"`
	DurationYears       int16        `json:"duration_years"`
	FirstLevel          int16        `json:"first_level"`
	EntryRequirements   *string      `json:"entry_requirements"`
	EntryRequirementsFr *string      `json:"entry_requirements_fr"`
}

func (Form) Authorize(r *web.Request) error {
	return auth.Authorize(r, access.Can(r, models.Foundation, models.Enter))
}

func (f *Form) Rules(r *web.Request) (validation.Rules, error) {
	unique := model.Unique[models.Programme]("code")
	if id := r.PathValue("programme"); id != "" {
		unique = unique.Ignore(id)
	}

	return validation.For(f,
		rule.Field(&f.DepartmentID, rule.Required, model.Exists[models.Department]()),
		rule.Field(&f.Code, rule.Required, rule.Max(20), rule.AlphaDash, unique),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.NameFr, rule.Max(255)),
		rule.Field(&f.Cycle, rule.Required, rule.In(models.Cycles...)),
		rule.Field(&f.DurationYears, rule.Required, rule.Between[int16](1, 8)),
		rule.Field(&f.FirstLevel, rule.Required, rule.In[int16](100, 200, 300, 400, 500, 600, 700, 800, 900)),
		rule.Field(&f.EntryRequirements, rule.Max(5000)),
		rule.Field(&f.EntryRequirementsFr, rule.Max(5000)),
	), nil
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := mayChange(r, form.DepartmentID); err != nil {
		return web.Fail(err)
	}

	programme := models.Programme{
		DepartmentID: form.DepartmentID, Code: form.Code, Name: form.Name, NameFr: form.NameFr,
		Cycle: form.Cycle, DurationYears: form.DurationYears, FirstLevel: form.FirstLevel,
		EntryRequirements: form.EntryRequirements, EntryRequirementsFr: form.EntryRequirementsFr,
	}
	if err := model.Create(r, &programme); err != nil {
		return web.Fail(err)
	}
	if err := audit.Record(r, audit.Entry{Action: "programme.created", Subject: &audit.Subject{Type: "programme", ID: programme.ID}, After: programme}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	programme, err := model.FromRoute[models.Programme](r, "programme")
	if err != nil {
		return web.Fail(err)
	}
	if err := mayChange(r, programme.DepartmentID); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := mayChange(r, form.DepartmentID); err != nil {
		return web.Fail(err)
	}

	before := programme
	err = model.Update(r, &programme, db.Values{
		"department_id": form.DepartmentID, "code": form.Code, "name": form.Name, "name_fr": form.NameFr,
		"cycle": form.Cycle, "duration_years": form.DurationYears, "first_level": form.FirstLevel,
		"entry_requirements": form.EntryRequirements, "entry_requirements_fr": form.EntryRequirementsFr,
	})
	if err != nil {
		return web.Fail(err)
	}
	if err := audit.Record(r, audit.Entry{Action: "programme.updated", Subject: &audit.Subject{Type: "programme", ID: programme.ID}, Before: before, After: programme}); err != nil {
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
