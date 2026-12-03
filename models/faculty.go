package models

import "time"

type FacultyKind string

const (
	KindFaculty   FacultyKind = "faculty"
	KindSchool    FacultyKind = "school"
	KindInstitute FacultyKind = "institute"
)

// Faculty is a faculty, school or affiliated institute: the unit a Dean or
// Director is appointed to.
type Faculty struct {
	ID             int64       `json:"id"`
	CampusID       *int64      `json:"campus_id"`
	Kind           FacultyKind `json:"kind" db:",default"`
	Code           string      `json:"code"`
	Name           string      `json:"name"`
	NameFr         *string     `json:"name_fr"`
	AffiliatedWith *string     `json:"affiliated_with"`
	CreatedAt      time.Time   `json:"created_at"`
	UpdatedAt      time.Time   `json:"updated_at"`

	Campus      *Campus      `json:"campus,omitzero" model:"belongs_to"`
	Departments []Department `json:"departments,omitzero" model:"has_many"`
}

func (Faculty) TableName() string { return "faculties" }

type Department struct {
	ID        int64     `json:"id"`
	FacultyID int64     `json:"faculty_id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	NameFr    *string   `json:"name_fr"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Faculty *Faculty `json:"faculty,omitzero" model:"belongs_to"`
}
