package models

import "time"

// AdmissionListSubject is how approval requests name an admission list.
const AdmissionListSubject = "admission_list"

type AdmissionListStatus string

const (
	AdmissionListPending  AdmissionListStatus = "pending"
	AdmissionListReturned AdmissionListStatus = "returned"
	AdmissionListApproved AdmissionListStatus = "approved"
)

// AdmissionList is one faculty's decisions in an intake, which its Dean
// approves before any applicant hears them.
type AdmissionList struct {
	ID                int64               `json:"id"`
	AdmissionIntakeID int64               `json:"admission_intake_id"`
	FacultyID         int64               `json:"faculty_id"`
	Code              string              `json:"code"`
	Version           int16               `json:"version" db:",default"`
	Status            AdmissionListStatus `json:"status"`
	ApprovalRequestID *int64              `json:"approval_request_id"`
	SentByID          int64               `json:"sent_by_id"`
	SentAt            time.Time           `json:"sent_at"`
	ApprovedAt        *time.Time          `json:"approved_at"`
	CreatedAt         time.Time           `json:"created_at"`
	UpdatedAt         time.Time           `json:"updated_at"`

	Intake  *AdmissionIntake `json:"intake,omitzero" model:"belongs_to,foreign_key=admission_intake_id"`
	Faculty *Faculty         `json:"faculty,omitzero" model:"belongs_to"`
	SentBy  *User            `json:"sent_by,omitzero" model:"belongs_to,foreign_key=sent_by_id"`
}

// Frozen is whether the list's decisions can no longer change: the Dean
// holds it, or approved it.
func (l AdmissionList) Frozen() bool {
	return l.Status == AdmissionListPending || l.Status == AdmissionListApproved
}
