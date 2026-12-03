package models

import "time"

// Course is one entry in the course bank, owned by a department.
type Course struct {
	ID             int64     `json:"id"`
	DepartmentID   int64     `json:"department_id"`
	Code           string    `json:"code"`
	Title          string    `json:"title"`
	TitleFr        *string   `json:"title_fr"`
	Credits        int16     `json:"credits"`
	LectureHours   int16     `json:"lecture_hours" db:",default"`
	TutorialHours  int16     `json:"tutorial_hours" db:",default"`
	PracticalHours int16     `json:"practical_hours" db:",default"`
	CoordinatorID  *int64    `json:"coordinator_id"`
	Shared         bool      `json:"shared" db:",default"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	Department    *Department          `json:"department,omitzero" model:"belongs_to"`
	Coordinator   *User                `json:"coordinator,omitzero" model:"belongs_to"`
	Prerequisites []CoursePrerequisite `json:"prerequisites,omitzero" model:"has_many"`
}

// CoursePrerequisite is one required course. Courses that share an
// alternative number can stand in for each other; every alternative must be
// met.
type CoursePrerequisite struct {
	ID               int64 `json:"id"`
	CourseID         int64 `json:"course_id"`
	RequiredCourseID int64 `json:"required_course_id"`
	Alternative      int16 `json:"alternative" db:",default"`
}

// CourseEquivalence says two courses count as the same, stored once with the
// lower id first.
type CourseEquivalence struct {
	ID           int64 `json:"id"`
	CourseID     int64 `json:"course_id"`
	EquivalentID int64 `json:"equivalent_id"`
}
