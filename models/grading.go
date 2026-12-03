package models

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

// AcademicRules are the institution's grading and progression rules. There
// is one row; until someone saves it, the defaults apply.
type AcademicRules struct {
	ID                  int64           `json:"id"`
	CAWeight            int16           `json:"ca_weight" db:"ca_weight,default"`
	ExamWeight          int16           `json:"exam_weight" db:",default"`
	PassMark            int16           `json:"pass_mark" db:",default"`
	CompensationEnabled bool            `json:"compensation_enabled" db:",default"`
	CompensationMinMark int16           `json:"compensation_min_mark" db:",default"`
	CompensationMinGPA  numeric.Decimal `json:"compensation_min_gpa" db:"compensation_min_gpa,default"`
	ProbationCGPA       numeric.Decimal `json:"probation_cgpa" db:"probation_cgpa,default"`
	ResitCapLetter      string          `json:"resit_cap_letter" db:",default"`
	AttendanceThreshold int16           `json:"attendance_threshold" db:",default"`
	MinCredits          int16           `json:"min_credits" db:",default"`
	MaxCredits          int16           `json:"max_credits" db:",default"`
	CreatedAt           time.Time       `json:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at"`
}

func (AcademicRules) TableName() string { return "academic_rules" }

// DefaultAcademicRules are the BRD defaults: CA 30 / exam 70, pass at 50,
// resits capped at C, 75% attendance and 18–36 credits a semester.
func DefaultAcademicRules() AcademicRules {
	return AcademicRules{
		CAWeight: 30, ExamWeight: 70, PassMark: 50,
		CompensationEnabled: true, CompensationMinMark: 35,
		CompensationMinGPA: numeric.MustParse("2.00"), ProbationCGPA: numeric.MustParse("1.50"),
		ResitCapLetter: "C", AttendanceThreshold: 75, MinCredits: 18, MaxCredits: 36,
	}
}

func CurrentAcademicRules(ctx context.Context) (AcademicRules, error) {
	rules, err := model.Query[AcademicRules]().OrderBy("id").First(ctx)
	if db.IsNotFound(err) {
		return DefaultAcademicRules(), nil
	}

	return rules, err
}

// GradeBand maps a range of whole marks out of 100 to a letter and its grade
// points.
type GradeBand struct {
	ID        int64           `json:"id"`
	Letter    string          `json:"letter"`
	MinMark   int16           `json:"min_mark"`
	MaxMark   int16           `json:"max_mark"`
	Points    numeric.Decimal `json:"points"`
	Passing   bool            `json:"passing"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}
