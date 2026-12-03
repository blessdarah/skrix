// Package calendar answers whether a period such as registration or marks
// entry is open, so other modules gate their actions on one rule.
package calendar

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Scope is where an action happens: the whole university, a faculty or a
// department.
type Scope struct {
	Type models.ScopeType
	ID   int64
}

var University = Scope{Type: models.ScopeUniversity}

func Faculty(id int64) Scope    { return Scope{Type: models.ScopeFaculty, ID: id} }
func Department(id int64) Scope { return Scope{Type: models.ScopeDepartment, ID: id} }

// IsWindowOpen reports whether a window of this kind is open now for the
// scope. A university-wide window covers every faculty and department, and
// a faculty's window covers its departments.
func IsWindowOpen(ctx context.Context, kind models.WindowKind, scope Scope) (bool, error) {
	covering, err := covers(ctx, scope)
	if err != nil {
		return false, err
	}

	now := date.Now(ctx)

	return model.Query[models.CalendarWindow]().
		WhereEq("kind", kind).
		WhereLe("opens_at", now).
		WhereGt("closes_at", now).
		WhereGroup(func(q *model.Builder[models.CalendarWindow]) *model.Builder[models.CalendarWindow] {
			q = q.WhereEq("scope_type", models.ScopeUniversity)
			for _, s := range covering {
				q = q.OrWhereGroup(func(q *model.Builder[models.CalendarWindow]) *model.Builder[models.CalendarWindow] {
					return q.WhereEq("scope_type", s.Type).WhereEq("scope_id", s.ID)
				})
			}
			return q
		}).
		Exists(ctx)
}

// covers lists the scopes whose windows apply to scope, besides the whole
// university.
func covers(ctx context.Context, scope Scope) ([]Scope, error) {
	switch scope.Type {
	case models.ScopeFaculty:
		return []Scope{scope}, nil
	case models.ScopeDepartment:
		department, err := model.Find[models.Department](ctx, scope.ID)
		if db.IsNotFound(err) {
			return []Scope{scope}, nil
		}
		if err != nil {
			return nil, err
		}
		return []Scope{scope, Faculty(department.FacultyID)}, nil
	}

	return nil, nil
}

// Current returns the academic year marked current, if any.
func Current(ctx context.Context) (*models.AcademicYear, error) {
	year, err := model.Query[models.AcademicYear]().WhereEq("is_current", true).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}

	return &year, err
}
