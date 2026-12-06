package models

import "time"

const CapRequestSubject = "programme_cap_request"

type CapRequestStatus string

const (
	CapRequestPending  CapRequestStatus = "pending"
	CapRequestReturned CapRequestStatus = "returned"
	CapRequestApproved CapRequestStatus = "approved"
)

// CapRequest asks a programme's Dean to raise the number of places an intake
// may offer on it.
type CapRequest struct {
	ID                int64            `json:"id"`
	ProgrammeID       int64            `json:"programme_id"`
	AdmissionIntakeID *int64           `json:"admission_intake_id"`
	CurrentCap        *int32           `json:"current_cap"`
	RequestedCap      int32            `json:"requested_cap"`
	Reason            *string          `json:"reason"`
	Status            CapRequestStatus `json:"status" db:",default"`
	RequestedByID     int64            `json:"requested_by_id"`
	ApprovalRequestID *int64           `json:"approval_request_id"`
	DecidedAt         *time.Time       `json:"decided_at"`
	CreatedAt         time.Time        `json:"created_at"`
	UpdatedAt         time.Time        `json:"updated_at"`

	Programme   *Programme `json:"programme,omitzero" model:"belongs_to"`
	RequestedBy *User      `json:"requested_by,omitzero" model:"belongs_to"`
}

func (CapRequest) TableName() string { return "programme_cap_requests" }
