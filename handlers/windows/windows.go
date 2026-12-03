package windows

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/audit"
	"app/models"
)

type Form struct {
	Kind       models.WindowKind `json:"kind"`
	SemesterID *int64            `json:"semester_id"`
	ScopeType  models.ScopeType  `json:"scope_type"`
	ScopeID    *int64            `json:"scope_id"`
	OpensAt    time.Time         `json:"opens_at"`
	ClosesAt   time.Time         `json:"closes_at"`
}

func (Form) Authorize(r *web.Request) error {
	return auth.Authorize(r, access.CanUniversityWide(r, models.Foundation, models.Enter))
}

func (f *Form) Rules() validation.Rules {
	scope := rule.Field(&f.ScopeID)
	switch f.ScopeType {
	case models.ScopeFaculty:
		scope = rule.Field(&f.ScopeID, rule.Required, model.Exists[models.Faculty]())
	case models.ScopeDepartment:
		scope = rule.Field(&f.ScopeID, rule.Required, model.Exists[models.Department]())
	}

	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In(models.WindowKinds...)),
		rule.Field(&f.SemesterID, model.Exists[models.Semester]()),
		rule.Field(&f.ScopeType, rule.Required, rule.In(models.ScopeUniversity, models.ScopeFaculty, models.ScopeDepartment)),
		scope,
		rule.Field(&f.OpensAt, rule.Required),
		rule.Field(&f.ClosesAt, rule.Required, rule.After(&f.OpensAt)),
	)
}

func (f Form) values() db.Values {
	scopeID := f.ScopeID
	if f.ScopeType == models.ScopeUniversity {
		scopeID = nil
	}

	return db.Values{"kind": f.Kind, "semester_id": f.SemesterID, "scope_type": f.ScopeType, "scope_id": scopeID, "opens_at": f.OpensAt, "closes_at": f.ClosesAt}
}

func Store(r *web.Request) *web.Response {
	year, err := model.FromRoute[models.AcademicYear](r, "year")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if invalid := semesterOf(r, year.ID, form.SemesterID); invalid != nil {
		return invalid
	}

	window := models.CalendarWindow{AcademicYearID: year.ID, Kind: form.Kind, SemesterID: form.SemesterID, ScopeType: form.ScopeType, OpensAt: form.OpensAt, ClosesAt: form.ClosesAt}
	if form.ScopeType != models.ScopeUniversity {
		window.ScopeID = form.ScopeID
	}
	if err := model.Create(r, &window); err != nil {
		return web.Fail(err)
	}

	if err := audit.Record(r, audit.Entry{Action: "calendar_window.created", Subject: &audit.Subject{Type: "calendar_window", ID: window.ID}, After: window}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	window, err := model.FromRoute[models.CalendarWindow](r, "window")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if invalid := semesterOf(r, window.AcademicYearID, form.SemesterID); invalid != nil {
		return invalid
	}

	before := window
	if err := model.Update(r, &window, form.values()); err != nil {
		return web.Fail(err)
	}

	if err := audit.Record(r, audit.Entry{Action: "calendar_window.updated", Subject: &audit.Subject{Type: "calendar_window", ID: window.ID}, Before: before, After: window}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// A window's semester must belong to the same academic year.
func semesterOf(r *web.Request, yearID int64, semesterID *int64) *web.Response {
	if semesterID == nil {
		return nil
	}

	belongs, err := model.Query[models.Semester]().WhereEq("id", *semesterID).WhereEq("academic_year_id", yearID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if !belongs {
		return web.Invalid("semester_id", "Choose a semester of this academic year.")
	}

	return nil
}
