package models

import "time"

type Cycle string

const (
	CycleLicence Cycle = "licence"
	CycleMaster  Cycle = "master"
	CyclePhD     Cycle = "phd"
)

var Cycles = []Cycle{CycleLicence, CycleMaster, CyclePhD}

type Programme struct {
	ID                  int64     `json:"id"`
	DepartmentID        int64     `json:"department_id"`
	Code                string    `json:"code"`
	Name                string    `json:"name"`
	NameFr              *string   `json:"name_fr"`
	Cycle               Cycle     `json:"cycle"`
	DurationYears       int16     `json:"duration_years"`
	FirstLevel          int16     `json:"first_level" db:",default"`
	EntryRequirements   *string   `json:"entry_requirements"`
	EntryRequirementsFr *string   `json:"entry_requirements_fr"`
	ApprovedCap         *int32    `json:"approved_cap"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`

	Department *Department       `json:"department,omitzero" model:"belongs_to"`
	Options    []ProgrammeOption `json:"options,omitzero" model:"has_many"`
}

// Levels are the years of study, such as 200, 300 and 400 for a three-year
// Licence entered at level 200.
func (p Programme) Levels() []int16 {
	levels := make([]int16, p.DurationYears)
	for i := range levels {
		levels[i] = p.FirstLevel + int16(i)*100
	}

	return levels
}

// ProgrammeOption is a specialisation students choose within a programme.
type ProgrammeOption struct {
	ID          int64     `json:"id"`
	ProgrammeID int64     `json:"programme_id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	NameFr      *string   `json:"name_fr"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
