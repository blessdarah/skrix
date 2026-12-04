package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

type ApplicationStatus string

const (
	ApplicationDraft       ApplicationStatus = "draft"
	ApplicationSubmitted   ApplicationStatus = "submitted"
	ApplicationInVetting   ApplicationStatus = "in_vetting"
	ApplicationNeedsInfo   ApplicationStatus = "needs_info"
	ApplicationShortlisted ApplicationStatus = "shortlisted"
	ApplicationWaitlisted  ApplicationStatus = "waitlisted"
	ApplicationAdmitted    ApplicationStatus = "admitted"
	ApplicationNotAdmitted ApplicationStatus = "not_admitted"
	ApplicationWithdrawn   ApplicationStatus = "withdrawn"
)

// ExamKind is the school-leaving system an applicant sat: the anglophone GCE
// or the francophone Baccalauréat.
type ExamKind string

const (
	ExamGCE ExamKind = "gce"
	ExamBac ExamKind = "bac"
)

// Grade is one subject on a result slip.
type Grade struct {
	Subject string `json:"subject"`
	Grade   string `json:"grade"`
}

// Sitting is one result slip: the GCE A or O Level, or the Bac or Probatoire.
// The Bac carries a series and an average out of 20 instead of subjects.
type Sitting struct {
	Session   string  `json:"session"`
	Centre    string  `json:"centre"`
	Candidate string  `json:"candidate"`
	Series    string  `json:"series"`
	Average   string  `json:"average"`
	Mention   string  `json:"mention"`
	Subjects  []Grade `json:"subjects"`
}

// ExamResults is what an applicant declares from their slips. Advanced is
// the A Level or the Bac; Ordinary the O Level or the Probatoire.
type ExamResults struct {
	Kind     ExamKind `json:"kind"`
	Advanced Sitting  `json:"advanced"`
	Ordinary Sitting  `json:"ordinary"`
}

// Decision is an admissions officer's call on an application, kept from the
// applicant until the Dean approves the admission list. Its fields never
// serialise with the application, so no applicant page can leak them; staff
// views send them explicitly.
type Decision string

const (
	DecisionShortlisted Decision = "shortlisted"
	DecisionWaitlisted  Decision = "waitlisted"
	DecisionNotAdmitted Decision = "not_admitted"
)

// Application is one person's application to an intake. The applicant fills
// it in over several sittings while it is a draft and the intake is open.
type Application struct {
	ID                    int64                 `json:"id"`
	AdmissionIntakeID     int64                 `json:"admission_intake_id"`
	UserID                int64                 `json:"user_id"`
	Number                *string               `json:"number"`
	Status                ApplicationStatus     `json:"status" db:",default"`
	DateOfBirth           *date.Date            `json:"date_of_birth"`
	Sex                   *string               `json:"sex"`
	Nationality           *string               `json:"nationality"`
	RegionOfOrigin        *string               `json:"region_of_origin"`
	TownOfOrigin          *string               `json:"town_of_origin"`
	IDType                *string               `json:"id_type"`
	IDLast4               *string               `json:"id_last4"`
	Address               *string               `json:"address"`
	EmergencyName         *string               `json:"emergency_name"`
	EmergencyRelationship *string               `json:"emergency_relationship"`
	EmergencyPhone        *string               `json:"emergency_phone"`
	Exam                  *db.JSON[ExamResults] `json:"exam"`
	SubmittedAt           *time.Time            `json:"submitted_at"`
	WithdrawnAt           *time.Time            `json:"withdrawn_at"`
	WithdrawReason        *string               `json:"withdraw_reason"`
	FeePaymentID          *int64                `json:"fee_payment_id"`
	Decision              *Decision             `json:"-"`
	DecisionProgrammeID   *int64                `json:"-"`
	DecisionNote          *string               `json:"-"`
	DecidedByID           *int64                `json:"-"`
	DecidedAt             *time.Time            `json:"-"`
	AdmissionListID       *int64                `json:"-"`
	CreatedAt             time.Time             `json:"created_at"`
	UpdatedAt             time.Time             `json:"updated_at"`

	Intake     *AdmissionIntake      `json:"intake,omitzero" model:"belongs_to,foreign_key=admission_intake_id"`
	User       *User                 `json:"user,omitzero" model:"belongs_to"`
	Choices    []ApplicationChoice   `json:"choices,omitzero" model:"has_many"`
	Documents  []ApplicationDocument `json:"documents,omitzero" model:"has_many"`
	FeePayment *Payment              `json:"fee_payment,omitzero" model:"belongs_to,foreign_key=fee_payment_id"`

	DecisionProgramme *Programme `json:"-" model:"belongs_to,foreign_key=decision_programme_id"`
	DecidedBy         *User      `json:"-" model:"belongs_to,foreign_key=decided_by_id"`
}

// ApplicationChoice is a programme the applicant asks for, ranked from 1.
type ApplicationChoice struct {
	ID            int64     `json:"id"`
	ApplicationID int64     `json:"application_id"`
	Rank          int16     `json:"rank"`
	ProgrammeID   int64     `json:"programme_id"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	Programme *Programme `json:"programme,omitzero" model:"belongs_to"`
}

type DocumentStatus string

const (
	DocumentUploaded DocumentStatus = "uploaded"
	DocumentVerified DocumentStatus = "verified"
	DocumentRejected DocumentStatus = "rejected"
)

// ApplicationDocument is the file uploaded for one of the intake's documents.
type ApplicationDocument struct {
	ID            int64          `json:"id"`
	ApplicationID int64          `json:"application_id"`
	Key           string         `json:"key"`
	StoredFileID  int64          `json:"stored_file_id"`
	Status        DocumentStatus `json:"status" db:",default"`
	Note          *string        `json:"note"`
	DueOn         *date.Date     `json:"due_on"`
	ReviewedByID  *int64         `json:"reviewed_by_id"`
	ReviewedAt    *time.Time     `json:"reviewed_at"`
	// PreviousStoredFileID is the file this one replaced after staff asked
	// for a clearer copy.
	PreviousStoredFileID *int64    `json:"previous_stored_file_id"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`

	StoredFile         *StoredFile `json:"stored_file,omitzero" model:"belongs_to"`
	PreviousStoredFile *StoredFile `json:"previous_stored_file,omitzero" model:"belongs_to,foreign_key=previous_stored_file_id"`
	ReviewedBy         *User       `json:"reviewed_by,omitzero" model:"belongs_to,foreign_key=reviewed_by_id"`
}
