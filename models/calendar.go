package models

import (
	"time"

	"go.laravel.com/date"
)

type AcademicYear struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	StartsOn  date.Date `json:"starts_on"`
	EndsOn    date.Date `json:"ends_on"`
	IsCurrent bool      `json:"is_current" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Semesters []Semester       `json:"semesters,omitzero" model:"has_many"`
	Windows   []CalendarWindow `json:"windows,omitzero" model:"has_many"`
}

type Semester struct {
	ID             int64     `json:"id"`
	AcademicYearID int64     `json:"academic_year_id"`
	Number         int16     `json:"number"`
	Name           string    `json:"name"`
	StartsOn       date.Date `json:"starts_on"`
	EndsOn         date.Date `json:"ends_on"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// WindowKind is a period that gates another module, such as registration or
// marks entry.
type WindowKind string

const (
	WindowAdmission    WindowKind = "admission"
	WindowRegistration WindowKind = "registration"
	WindowAddDrop      WindowKind = "add_drop"
	WindowTeaching     WindowKind = "teaching"
	WindowMarksEntry   WindowKind = "marks_entry"
	WindowExams        WindowKind = "exams"
	WindowPublication  WindowKind = "publication"
	WindowResits       WindowKind = "resits"
)

var WindowKinds = []WindowKind{WindowAdmission, WindowRegistration, WindowAddDrop, WindowTeaching, WindowMarksEntry, WindowExams, WindowPublication, WindowResits}

type CalendarWindow struct {
	ID             int64      `json:"id"`
	AcademicYearID int64      `json:"academic_year_id"`
	SemesterID     *int64     `json:"semester_id"`
	Kind           WindowKind `json:"kind"`
	ScopeType      ScopeType  `json:"scope_type" db:",default"`
	ScopeID        *int64     `json:"scope_id"`
	OpensAt        time.Time  `json:"opens_at"`
	ClosesAt       time.Time  `json:"closes_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	AcademicYear *AcademicYear `json:"academic_year,omitzero" model:"belongs_to"`
}

func (w CalendarWindow) OpenAt(now time.Time) bool {
	return !now.Before(w.OpensAt) && now.Before(w.ClosesAt)
}
