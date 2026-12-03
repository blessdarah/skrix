package access

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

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

// CoversDepartment reports whether the active role reaches a department: a
// university role reaches every department, a faculty role those in its
// faculty, and a department role only its own.
func CoversDepartment(active *models.RoleAssignment, department models.Department) bool {
	if active == nil {
		return false
	}

	switch active.ScopeType {
	case models.ScopeUniversity:
		return true
	case models.ScopeFaculty:
		return active.ScopeID != nil && *active.ScopeID == department.FacultyID
	case models.ScopeDepartment:
		return active.ScopeID != nil && *active.ScopeID == department.ID
	default:
		return false
	}
}

// CanInDepartment is Can for a record a department owns: the active role
// must hold the level and reach that department.
func CanInDepartment(r *web.Request, domain models.Domain, level models.Level, department models.Department) auth.Ability[models.User] {
	return func(*models.User) error {
		active, err := Active(r)
		if err != nil {
			return err
		}

		return auth.Allow(active != nil && active.Role != nil && active.Role.Grants(domain, level) && CoversDepartment(active, department))
	}
}

// DepartmentCheck returns CanInDepartment as a plain function, for code that
// checks many departments at once, such as a spreadsheet import.
func DepartmentCheck(r *web.Request, domain models.Domain, level models.Level) (func(models.Department) bool, error) {
	active, err := Active(r)
	if err != nil {
		return nil, err
	}

	return func(department models.Department) bool {
		return active != nil && active.Role != nil && active.Role.Grants(domain, level) && CoversDepartment(active, department)
	}, nil
}
