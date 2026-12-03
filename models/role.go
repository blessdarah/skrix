package models

import (
	"strings"
	"time"

	"go.laravel.com/db"
)

// Domain is one column of the BRD's "who can do what" matrix.
type Domain string

const (
	Foundation Domain = "foundation"
	Lifecycle  Domain = "lifecycle"
	Teaching   Domain = "teaching"
	Assessment Domain = "assessment"
	Finance    Domain = "finance"
	CampusLife Domain = "campus"
	People     Domain = "people"
)

// Level is one letter of the matrix: view, enter, approve or publish. They
// are separate grants, not a ladder: a Registrar publishes results without
// entering them.
type Level string

const (
	View    Level = "V"
	Enter   Level = "E"
	Approve Level = "A"
	Publish Level = "P"
)

type ScopeType string

const (
	ScopeUniversity     ScopeType = "university"
	ScopeFaculty        ScopeType = "faculty"
	ScopeDepartment     ScopeType = "department"
	ScopeCourseOffering ScopeType = "course_offering"
	ScopeSession        ScopeType = "session"
	ScopeHall           ScopeType = "hall"
	ScopeOffice         ScopeType = "office"
	ScopeSelf           ScopeType = "self"
)

type Permissions map[Domain]string

type Role struct {
	ID          int64                `json:"id"`
	Key         string               `json:"key"`
	Name        string               `json:"name"`
	ScopeType   ScopeType            `json:"scope_type"`
	Permissions db.JSON[Permissions] `json:"permissions"`
	SessionRole bool                 `json:"session_role" db:",default"`
	CreatedAt   time.Time            `json:"created_at"`
	UpdatedAt   time.Time            `json:"updated_at"`
}

// Grants reports whether the role holds level in domain. Any access to a
// domain includes seeing it.
func (role Role) Grants(domain Domain, level Level) bool {
	held := role.Permissions.V[domain]
	if level == View {
		return held != ""
	}

	return strings.Contains(held, string(level))
}
