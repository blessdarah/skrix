package models

import (
	"time"

	"go.laravel.com/db"
)

type ApprovalStatus string

const (
	ApprovalPending   ApprovalStatus = "pending"
	ApprovalApproved  ApprovalStatus = "approved"
	ApprovalReturned  ApprovalStatus = "returned"
	ApprovalWithdrawn ApprovalStatus = "withdrawn"
)

// ApprovalStep names who decides at one point of a chain: a role, and the
// scope that role must hold, such as the Dean of the faculty that owns a
// curriculum.
type ApprovalStep struct {
	Label     string    `json:"label"`
	RoleKey   string    `json:"role_key"`
	ScopeType ScopeType `json:"scope_type"`
	ScopeID   *int64    `json:"scope_id"`
}

type ApprovalRequest struct {
	ID               int64                   `json:"id"`
	SubjectType      string                  `json:"subject_type"`
	SubjectID        int64                   `json:"subject_id"`
	Title            string                  `json:"title"`
	Link             *string                 `json:"link"`
	Chain            db.JSON[[]ApprovalStep] `json:"chain"`
	CurrentStep      int                     `json:"current_step" db:",default"`
	Status           ApprovalStatus          `json:"status" db:",default"`
	WaitingRoleKey   *string                 `json:"waiting_role_key"`
	WaitingScopeType *ScopeType              `json:"waiting_scope_type"`
	WaitingScopeID   *int64                  `json:"waiting_scope_id"`
	SubmittedByID    int64                   `json:"submitted_by_id"`
	SubmittedAt      time.Time               `json:"submitted_at" db:",default"`
	DecidedAt        *time.Time              `json:"decided_at"`
	CreatedAt        time.Time               `json:"created_at"`
	UpdatedAt        time.Time               `json:"updated_at"`

	SubmittedBy *User            `json:"submitted_by,omitzero" model:"belongs_to"`
	Actions     []ApprovalAction `json:"actions,omitzero" model:"has_many"`
}

func (a ApprovalRequest) Step() *ApprovalStep {
	if a.CurrentStep < 0 || a.CurrentStep >= len(a.Chain.V) {
		return nil
	}

	return &a.Chain.V[a.CurrentStep]
}

type ApprovalAction struct {
	ID                int64     `json:"id"`
	ApprovalRequestID int64     `json:"approval_request_id"`
	Step              int       `json:"step"`
	Action            string    `json:"action"`
	ActorID           int64     `json:"actor_id"`
	RoleAssignmentID  *int64    `json:"role_assignment_id"`
	ActingForID       *int64    `json:"acting_for_id"`
	Comment           *string   `json:"comment"`
	At                time.Time `json:"at" db:",default"`

	Actor *User `json:"actor,omitzero" model:"belongs_to"`
}
