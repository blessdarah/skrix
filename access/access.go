// Package access answers who is acting, in which role and over what scope.
package access

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const sessionKey = "active_role_assignment"

// Assignments returns the roles the user holds right now, with their role
// loaded, in the order they were granted.
func Assignments(r *web.Request, user *models.User) ([]models.RoleAssignment, error) {
	return model.Query[models.RoleAssignment]().
		With("role").
		WhereEq("user_id", user.ID).
		Scope(models.ActiveAssignments(date.Now(r))).
		OrderBy("id").
		Get(r)
}

// Active returns the assignment the signed-in user is acting under: the one
// they chose, while it is still current, or else their first. It is nil for
// guests and for users who hold no role.
func Active(r *web.Request) (*models.RoleAssignment, error) {
	user := models.CurrentUser(r)
	if user == nil {
		return nil, nil
	}

	assignments, err := Assignments(r, user)
	if err != nil || len(assignments) == 0 {
		return nil, err
	}

	if chosen, ok := r.Session().Value[int64](sessionKey); ok {
		for i := range assignments {
			if assignments[i].ID == chosen {
				return &assignments[i], nil
			}
		}
	}

	return &assignments[0], nil
}

// Choose makes one of the user's current assignments the active one. It
// reports false when the assignment isn't theirs or has ended.
func Choose(r *web.Request, assignmentID int64) (*models.RoleAssignment, bool, error) {
	user := models.CurrentUser(r)
	if user == nil {
		return nil, false, nil
	}

	assignments, err := Assignments(r, user)
	if err != nil {
		return nil, false, err
	}

	for i := range assignments {
		if assignments[i].ID == assignmentID {
			r.Session().Put(sessionKey, assignmentID)
			return &assignments[i], true, nil
		}
	}

	return nil, false, nil
}

// Can allows the action when the active role grants the level in the domain.
func Can(r *web.Request, domain models.Domain, level models.Level) auth.Ability[models.User] {
	return func(*models.User) error {
		active, err := Active(r)
		if err != nil {
			return err
		}

		return auth.Allow(active != nil && active.Role != nil && active.Role.Grants(domain, level))
	}
}

// CanUniversityWide is Can for changes that reach the whole institution,
// such as settings, the academic structure and the calendar: the active role
// must hold the level at university scope, not just within a faculty or
// department.
func CanUniversityWide(r *web.Request, domain models.Domain, level models.Level) auth.Ability[models.User] {
	return func(*models.User) error {
		active, err := Active(r)
		if err != nil {
			return err
		}

		return auth.Allow(active != nil && active.ScopeType == models.ScopeUniversity && active.Role != nil && active.Role.Grants(domain, level))
	}
}

// Home is where a user lands after signing in: students in their portal,
// everyone else in the staff workspace.
func Home(r *web.Request, user *models.User) (string, error) {
	assignments, err := Assignments(r, user)
	if err != nil {
		return "", err
	}

	for _, assignment := range assignments {
		if assignment.ScopeType != models.ScopeSelf {
			return "/staff", nil
		}
	}
	for _, assignment := range assignments {
		if assignment.Role != nil && assignment.Role.Key != ApplicantRole {
			return "/student", nil
		}
	}
	if len(assignments) > 0 {
		return "/apply/applications", nil
	}

	return "/staff", nil
}
