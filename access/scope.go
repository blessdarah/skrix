package access

import (
	"go.laravel.com/model"

	"app/models"
)

// Columns names, for one model, the column that holds each kind of scope,
// such as {ScopeDepartment: "department_id", ScopeFaculty: "faculty_id"}.
type Columns map[models.ScopeType]string

// Within limits a list query to the active assignment's scope. University
// roles see every row; a scope the model has no column for, or no active
// role at all, sees none, so a missing mapping fails closed.
//
//	model.Query[models.Course]().Scope(access.Within[models.Course](active, access.Columns{
//		models.ScopeDepartment: "department_id",
//		models.ScopeFaculty:    "faculty_id",
//	}))
func Within[T any](active *models.RoleAssignment, columns Columns) func(*model.Builder[T]) *model.Builder[T] {
	return func(q *model.Builder[T]) *model.Builder[T] {
		if active == nil {
			return q.WhereRaw("1 = 0")
		}

		if active.ScopeType == models.ScopeUniversity {
			return q
		}

		column, ok := columns[active.ScopeType]
		if !ok {
			return q.WhereRaw("1 = 0")
		}

		if active.ScopeType == models.ScopeSelf {
			return q.WhereEq(column, active.UserID)
		}

		if active.ScopeID == nil {
			return q.WhereRaw("1 = 0")
		}

		return q.WhereEq(column, *active.ScopeID)
	}
}
