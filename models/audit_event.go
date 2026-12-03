package models

import (
	"encoding/json"
	"net/netip"
	"time"

	"go.laravel.com/db"
)

// AuditEvent is append-only: write them through the audit package, never
// update or delete them. The database rejects both.
type AuditEvent struct {
	ID               int64                     `json:"id"`
	ActorID          *int64                    `json:"actor_id"`
	RoleAssignmentID *int64                    `json:"role_assignment_id"`
	RoleKey          *string                   `json:"role_key"`
	ScopeType        *ScopeType                `json:"scope_type"`
	ScopeID          *int64                    `json:"scope_id"`
	SubjectType      *string                   `json:"subject_type"`
	SubjectID        *int64                    `json:"subject_id"`
	Action           string                    `json:"action"`
	Before           *db.JSON[json.RawMessage] `json:"before"`
	After            *db.JSON[json.RawMessage] `json:"after"`
	IP               *netip.Addr               `json:"ip"`
	At               time.Time                 `json:"at" db:",default"`
}
