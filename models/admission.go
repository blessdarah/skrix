package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

type IntakeStatus string

const (
	IntakeDraft    IntakeStatus = "draft"
	IntakeOpen     IntakeStatus = "open"
	IntakeClosed   IntakeStatus = "closed"
	IntakeArchived IntakeStatus = "archived"
)

// Route is how a programme picks its students: on the file, by a written
// entrance exam (concours), or on the file then an interview.
type Route string

const (
	RouteOnFile          Route = "on_file"
	RouteConcours        Route = "concours"
	RouteOnFileInterview Route = "on_file_interview"
)

var Routes = []Route{RouteOnFile, RouteConcours, RouteOnFileInterview}

// IntakeDocument is a document applicants upload with their application.
type IntakeDocument struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	LabelFr  string `json:"label_fr"`
	Required bool   `json:"required"`
}

// AdmissionIntake is one admissions campaign, such as "2026/27 · Main
// intake": the programmes that take students and how many, the fees, the
// documents asked for and the dates. Admissions sets it up as a draft and
// opens it; applicants can apply between opens_on and closes_on.
type AdmissionIntake struct {
	ID             int64                     `json:"id"`
	AcademicYearID int64                     `json:"academic_year_id"`
	Code           string                    `json:"code"`
	Name           string                    `json:"name"`
	NameFr         *string                   `json:"name_fr"`
	Status         IntakeStatus              `json:"status" db:",default"`
	OpensOn        *date.Date                `json:"opens_on"`
	ClosesOn       *date.Date                `json:"closes_on"`
	ListDueOn      *date.Date                `json:"list_due_on"`
	LettersBy      *date.Date                `json:"letters_by"`
	AcceptBy       *date.Date                `json:"accept_by"`
	MaxChoices     int16                     `json:"max_choices" db:",default"`
	FormFee        int64                     `json:"form_fee"`
	AcceptanceFee  int64                     `json:"acceptance_fee"`
	Documents      db.JSON[[]IntakeDocument] `json:"documents"`
	CreatedByID    int64                     `json:"created_by_id"`
	OpenedByID     *int64                    `json:"opened_by_id"`
	OpenedAt       *time.Time                `json:"opened_at"`
	ClosedAt       *time.Time                `json:"closed_at"`
	CreatedAt      time.Time                 `json:"created_at"`
	UpdatedAt      time.Time                 `json:"updated_at"`

	AcademicYear *AcademicYear     `json:"academic_year,omitzero" model:"belongs_to"`
	Programmes   []IntakeProgramme `json:"programmes,omitzero" model:"has_many,foreign_key=admission_intake_id"`
	CreatedBy    *User             `json:"created_by,omitzero" model:"belongs_to"`
	OpenedBy     *User             `json:"opened_by,omitzero" model:"belongs_to,foreign_key=opened_by_id"`
}

// TakingApplications reports whether applicants can apply on the day given.
func (i AdmissionIntake) TakingApplications(on date.Date) bool {
	return i.Status == IntakeOpen && i.OpensOn != nil && i.ClosesOn != nil &&
		!on.Before(*i.OpensOn) && !on.After(*i.ClosesOn)
}

// IntakeProgramme is a programme that takes students in an intake, with its
// places.
type IntakeProgramme struct {
	ID                int64      `json:"id"`
	AdmissionIntakeID int64      `json:"admission_intake_id"`
	ProgrammeID       int64      `json:"programme_id"`
	Places            int32      `json:"places"`
	Route             Route      `json:"route" db:",default"`
	ExamOn            *date.Date `json:"exam_on"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`

	Programme *Programme `json:"programme,omitzero" model:"belongs_to"`
}

func (IntakeProgramme) TableName() string { return "admission_intake_programmes" }
