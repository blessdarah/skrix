package models

import (
	"time"

	"go.laravel.com/model"
)

// RoleAssignment is a role held at a scope: "Dean" means nothing until it
// says which faculty. One person may hold several and switch between them.
type RoleAssignment struct {
	ID          int64      `json:"id"`
	UserID      int64      `json:"user_id"`
	RoleID      int64      `json:"role_id"`
	ScopeType   ScopeType  `json:"scope_type"`
	ScopeID     *int64     `json:"scope_id"`
	StartsAt    time.Time  `json:"starts_at" db:",default"`
	EndsAt      *time.Time `json:"ends_at"`
	ExpiredAt   *time.Time `json:"expired_at"`
	ActingForID *int64     `json:"acting_for_id"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Role *Role `json:"role,omitzero" model:"belongs_to"`
	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (a RoleAssignment) ActiveAt(now time.Time) bool {
	return a.ExpiredAt == nil && !a.StartsAt.After(now) && (a.EndsAt == nil || a.EndsAt.After(now))
}

func ActiveAssignments(now time.Time) func(*model.Builder[RoleAssignment]) *model.Builder[RoleAssignment] {
	return func(q *model.Builder[RoleAssignment]) *model.Builder[RoleAssignment] {
		return q.WhereNull("expired_at").
			WhereLe("starts_at", now).
			WhereGroup(func(q *model.Builder[RoleAssignment]) *model.Builder[RoleAssignment] {
				return q.WhereNull("ends_at").OrWhereGt("ends_at", now)
			})
	}
}
