package programmes

import (
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/models"
)

type intake struct {
	ID         int64                   `json:"id"`
	IntakeYear int16                   `json:"intake_year"`
	Option     *string                 `json:"option"`
	OptionID   *int64                  `json:"programme_option_id"`
	Status     models.CurriculumStatus `json:"status"`
}

// Show opens a programme on its newest curriculum, or on the empty state
// when it has none yet.
func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, access.Can(r, models.Foundation, models.View)); err != nil {
		return web.Fail(err)
	}
	programme, err := model.FromRoute[models.Programme](r, "programme")
	if err != nil {
		return web.Fail(err)
	}

	latest, err := model.Query[models.Curriculum]().WhereEq("programme_id", programme.ID).
		OrderByDesc("intake_year").OrderByDesc("id").First(r)
	if err == nil {
		return web.Redirect("/staff/academics/curricula/" + strconv.FormatInt(latest.ID, 10))
	}
	if !db.IsNotFound(err) {
		return web.Fail(err)
	}

	props, err := Record(r, programme)
	if err != nil {
		return web.Fail(err)
	}
	props["curriculum"] = nil

	return inertia.Render("Academics/Programme", props)
}

// Record is what every tab of a programme's page needs: the programme, its
// intakes' curricula, the rules curricula are held to and what the person
// may change.
func Record(r *web.Request, programme models.Programme) (inertia.Props, error) {
	if err := model.Load(r, &programme, "department.faculty", "options"); err != nil {
		return nil, err
	}

	curricula, err := model.Query[models.Curriculum]().With("option").WhereEq("programme_id", programme.ID).
		OrderByDesc("intake_year").OrderByDesc("id").Get(r)
	if err != nil {
		return nil, err
	}
	intakes := make([]intake, len(curricula))
	for i, c := range curricula {
		intakes[i] = intake{ID: c.ID, IntakeYear: c.IntakeYear, OptionID: c.ProgrammeOptionID, Status: c.Status}
		if c.Option != nil {
			intakes[i].Option = &c.Option.Name
		}
	}

	departments, err := model.Query[models.Department]().OrderBy("code").Get(r)
	if err != nil {
		return nil, err
	}
	may, err := access.DepartmentCheck(r, models.Foundation, models.Enter)
	if err != nil {
		return nil, err
	}
	editable := []models.Department{}
	for _, d := range departments {
		if may(d) {
			editable = append(editable, d)
		}
	}

	rules, err := models.CurrentAcademicRules(r)
	if err != nil {
		return nil, err
	}

	return inertia.Props{
		"programme":   programme,
		"intakes":     intakes,
		"departments": editable,
		"canManage":   programme.Department != nil && may(*programme.Department),
		"cycles":      models.Cycles,
		"rules":       map[string]int16{"min_credits": rules.MinCredits, "max_credits": rules.MaxCredits, "pass_mark": rules.PassMark},
	}, nil
}
