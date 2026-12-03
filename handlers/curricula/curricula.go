package curricula

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/audit"
	"app/curricula"
	"app/handlers/programmes"
	"app/models"
)

type Form struct {
	IntakeYear        int16  `json:"intake_year"`
	ProgrammeOptionID *int64 `json:"programme_option_id"`
	CopyFromID        *int64 `json:"copy_from_id"`
}

func (f *Form) Rules(r *web.Request) (validation.Rules, error) {
	programme := r.PathValue("programme")

	return validation.For(f,
		rule.Field(&f.IntakeYear, rule.Required, rule.Between[int16](2000, 2100)),
		rule.Field(&f.ProgrammeOptionID, model.Exists[models.ProgrammeOption]().Where("programme_id", programme)),
		rule.Field(&f.CopyFromID, model.Exists[models.Curriculum]().Where("programme_id", programme)),
	), nil
}

// Store starts a draft curriculum for an intake, empty or copied from an
// earlier one.
func Store(r *web.Request) *web.Response {
	programme, err := model.FromRoute[models.Programme](r, "programme")
	if err != nil {
		return web.Fail(err)
	}
	department, err := model.Find[models.Department](r, programme.DepartmentID)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, access.CanInDepartment(r, models.Foundation, models.Enter, department)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	taken := model.Query[models.Curriculum]().WhereEq("programme_id", programme.ID).WhereEq("intake_year", form.IntakeYear)
	if form.ProgrammeOptionID == nil {
		taken = taken.WhereNull("programme_option_id")
	} else {
		taken = taken.WhereEq("programme_option_id", *form.ProgrammeOptionID)
	}
	if exists, err := taken.Exists(r); err != nil {
		return web.Fail(err)
	} else if exists {
		return web.Invalid("intake_year", "This intake already has a curriculum.")
	}

	curriculum := models.Curriculum{
		ProgrammeID: programme.ID, ProgrammeOptionID: form.ProgrammeOptionID,
		IntakeYear: form.IntakeYear, Status: models.CurriculumDraft, CreatedByID: r.User[models.User]().ID,
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &curriculum); err != nil {
			return err
		}
		if form.CopyFromID == nil {
			return nil
		}
		from, err := model.Find[models.Curriculum](ctx, *form.CopyFromID)
		if err != nil {
			return err
		}

		return curricula.CopyInto(ctx, from, curriculum)
	})
	if err != nil {
		return web.Fail(err)
	}
	if err := audit.Record(r, audit.Entry{Action: "curriculum.created", Subject: &audit.Subject{Type: "curriculum", ID: curriculum.ID}, After: curriculum}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/staff/academics/curricula/" + strconv.FormatInt(curriculum.ID, 10))
}

type step struct {
	Title string `json:"title"`
	Meta  string `json:"meta,omitempty"`
	State string `json:"state"`
}

type event struct {
	Action  string    `json:"action"`
	Actor   string    `json:"actor"`
	Comment *string   `json:"comment"`
	At      time.Time `json:"at"`
}

type courseOption struct {
	ID      int64  `json:"id"`
	Code    string `json:"code"`
	Title   string `json:"title"`
	Credits int16  `json:"credits"`
}

// Show is one curriculum: its courses by level and semester, credit
// limits, where it is in approval, and what the person may do with it.
func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, access.Can(r, models.Foundation, models.View)); err != nil {
		return web.Fail(err)
	}

	curriculum, err := model.FromRoute[models.Curriculum](r, "curriculum")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Load(r, &curriculum, "programme", "option", "courses.course", "terms"); err != nil {
		return web.Fail(err)
	}
	programme, department, err := curricula.Unit(r, curriculum)
	if err != nil {
		return web.Fail(err)
	}

	problems, err := curricula.Problems(r, curriculum)
	if err != nil {
		return web.Fail(err)
	}

	canEdit := curricula.MayEdit(r, curriculum, department) == nil
	canSubmit := canEdit && isHeadOf(r, department)
	canPublish := false
	if curriculum.Status == models.CurriculumApproved {
		if canPublish, err = auth.Can(r, access.CanUniversityWide(r, models.Foundation, models.Enter)); err != nil {
			return web.Fail(err)
		}
	}

	steps, history, err := approval(r, curriculum)
	if err != nil {
		return web.Fail(err)
	}

	options := []courseOption{}
	if canEdit {
		courses, err := model.Query[models.Course]().OrderBy("code").Limit(2000).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, c := range courses {
			if curricula.Offers(department, c) {
				options = append(options, courseOption{c.ID, c.Code, c.Title, c.Credits})
			}
		}
	}

	changes, err := audit.Trail(r, audit.Subject{Type: "curriculum", ID: curriculum.ID}, 50)
	if err != nil {
		return web.Fail(err)
	}

	props, err := programmes.Record(r, programme)
	if err != nil {
		return web.Fail(err)
	}
	props["curriculum"], props["levels"], props["problems"] = curriculum, programme.Levels(), problems
	props["steps"], props["history"], props["changes"], props["courses"] = steps, history, changes, options
	props["canEdit"], props["canSubmit"], props["canPublish"] = canEdit, canSubmit, canPublish

	return inertia.Render("Academics/Programme", props)
}

func isHeadOf(r *web.Request, department models.Department) bool {
	active, err := access.Active(r)

	return err == nil && active != nil && active.Role != nil && active.Role.Key == "head_of_department" &&
		active.ScopeType == models.ScopeDepartment && active.ScopeID != nil && *active.ScopeID == department.ID
}

// approval lays out the curriculum's approval as timeline steps, and lists
// every decision with its comment, so a returned curriculum shows why.
func approval(ctx context.Context, curriculum models.Curriculum) ([]step, []event, error) {
	steps := []step{{Title: "Drafted by the department", State: "done"}}
	history := []event{}

	var request *models.ApprovalRequest
	if curriculum.ApprovalRequestID != nil {
		found, err := model.Query[models.ApprovalRequest]().With("actions.actor").WhereEq("id", *curriculum.ApprovalRequestID).Sole(ctx)
		if err != nil && !db.IsNotFound(err) {
			return nil, nil, err
		}
		if err == nil {
			request = &found
		}
	}

	submitted := step{Title: "Submitted by the Head of Department", State: "upcoming"}
	if request != nil && curriculum.Status != models.CurriculumReturned {
		submitted.State = "done"
	} else if curriculum.Editable() {
		submitted.State = "current"
	}
	steps = append(steps, submitted)

	department, err := departmentOf(ctx, curriculum)
	if err != nil {
		return nil, nil, err
	}
	for i, s := range curricula.Chain(department) {
		state := "upcoming"
		switch {
		case curriculum.Status == models.CurriculumApproved || curriculum.Status == models.CurriculumPublished:
			state = "done"
		case curriculum.Status == models.CurriculumSubmitted && request != nil && i < request.CurrentStep:
			state = "done"
		case curriculum.Status == models.CurriculumSubmitted && request != nil && i == request.CurrentStep:
			state = "current"
		}
		steps = append(steps, step{Title: s.Label, State: state})
	}

	published := step{Title: "Published by the Registrar", State: "upcoming"}
	switch curriculum.Status {
	case models.CurriculumPublished:
		published.State = "done"
	case models.CurriculumApproved:
		published.State = "current"
	}
	steps = append(steps, published)

	if request != nil {
		for _, a := range request.Actions {
			actor := ""
			if a.Actor != nil {
				actor = a.Actor.Name
			}
			history = append(history, event{a.Action, actor, a.Comment, a.At})
		}
	}

	return steps, history, nil
}

func departmentOf(ctx context.Context, curriculum models.Curriculum) (models.Department, error) {
	_, department, err := curricula.Unit(ctx, curriculum)

	return department, err
}
