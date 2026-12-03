package models

import "time"

// CurriculumSubject is how approval requests name a curriculum.
const CurriculumSubject = "curriculum"

type CurriculumStatus string

const (
	CurriculumDraft     CurriculumStatus = "draft"
	CurriculumSubmitted CurriculumStatus = "submitted"
	CurriculumReturned  CurriculumStatus = "returned"
	CurriculumApproved  CurriculumStatus = "approved"
	CurriculumPublished CurriculumStatus = "published"
)

// Curriculum is what a programme's students of one intake must take. Students
// are judged against the curriculum of the intake they entered with, so a
// published one never changes; the next intake gets its own.
type Curriculum struct {
	ID                int64            `json:"id"`
	ProgrammeID       int64            `json:"programme_id"`
	ProgrammeOptionID *int64           `json:"programme_option_id"`
	IntakeYear        int16            `json:"intake_year"`
	Status            CurriculumStatus `json:"status" db:",default"`
	ApprovalRequestID *int64           `json:"approval_request_id"`
	CreatedByID       int64            `json:"created_by_id"`
	PublishedByID     *int64           `json:"published_by_id"`
	PublishedAt       *time.Time       `json:"published_at"`
	CreatedAt         time.Time        `json:"created_at"`
	UpdatedAt         time.Time        `json:"updated_at"`

	Programme *Programme         `json:"programme,omitzero" model:"belongs_to"`
	CreatedBy *User              `json:"created_by,omitzero" model:"belongs_to"`
	Option    *ProgrammeOption   `json:"option,omitzero" model:"belongs_to,foreign_key=programme_option_id"`
	Courses   []CurriculumCourse `json:"courses,omitzero" model:"has_many"`
	Terms     []CurriculumTerm   `json:"terms,omitzero" model:"has_many"`
}

func (Curriculum) TableName() string { return "curricula" }

// Editable reports whether the curriculum's courses and credit rules may
// still change: only before it is submitted, or once it is returned.
func (c Curriculum) Editable() bool {
	return c.Status == CurriculumDraft || c.Status == CurriculumReturned
}

type CourseKind string

const (
	CourseCore     CourseKind = "core"
	CourseElective CourseKind = "elective"
)

type CurriculumCourse struct {
	ID           int64      `json:"id"`
	CurriculumID int64      `json:"curriculum_id"`
	CourseID     int64      `json:"course_id"`
	Level        int16      `json:"level"`
	Semester     int16      `json:"semester"`
	Kind         CourseKind `json:"kind" db:",default"`

	Course *Course `json:"course,omitzero" model:"belongs_to"`
}

// CurriculumTerm holds the credit limits for one level and semester.
type CurriculumTerm struct {
	ID           int64 `json:"id"`
	CurriculumID int64 `json:"curriculum_id"`
	Level        int16 `json:"level"`
	Semester     int16 `json:"semester"`
	MinCredits   int16 `json:"min_credits"`
	MaxCredits   int16 `json:"max_credits"`
}
