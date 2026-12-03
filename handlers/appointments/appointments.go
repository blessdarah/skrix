package appointments

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/audit"
	"app/models"
)

// Appointment names the Dean of a faculty or the Head of a department.
type Appointment struct {
	Role   string `json:"role"`
	UnitID int64  `json:"unit_id"`
	UserID int64  `json:"user_id"`
}

func (Appointment) Authorize(r *web.Request) error {
	return auth.Authorize(r, access.CanUniversityWide(r, models.Foundation, models.Enter))
}

func (f *Appointment) Rules() validation.Rules {
	unit := rule.Field(&f.UnitID, rule.Required, model.Exists[models.Faculty]())
	if f.Role == "head_of_department" {
		unit = rule.Field(&f.UnitID, rule.Required, model.Exists[models.Department]())
	}

	return validation.For(f,
		rule.Field(&f.Role, rule.Required, rule.In("dean", "head_of_department")),
		unit,
		rule.Field(&f.UserID, rule.Required, model.Exists[models.User]().Where("status", models.UserActive)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Appointment]()
	if err != nil {
		return web.Fail(err)
	}

	if form.UserID == r.User[models.User]().ID {
		return web.Invalid("user_id", "Someone else must make your own appointment.")
	}

	user, err := model.Find[models.User](r, form.UserID)
	if err != nil {
		return web.Fail(err)
	}

	scope := models.ScopeFaculty
	if form.Role == "head_of_department" {
		scope = models.ScopeDepartment
	}

	appointed, ended, err := access.Appoint(r, user, form.Role, scope, form.UnitID)
	if err != nil {
		return web.Fail(err)
	}

	err = audit.Record(r, audit.Entry{
		Action:  "appointment.made",
		Subject: &audit.Subject{Type: "role_assignment", ID: appointed.ID},
		Before:  ended,
		After:   appointed,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
