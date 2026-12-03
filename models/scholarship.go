package models

import (
	"time"

	"go.laravel.com/db"
)

// SchemeSubject is how approval requests name a scholarship scheme.
const SchemeSubject = "scholarship_scheme"

type SchemeKind string

const (
	SchemePercentage SchemeKind = "percentage"
	SchemeFixed      SchemeKind = "fixed"
	SchemeFull       SchemeKind = "full"
)

type SchemeStatus string

const (
	SchemeDraft     SchemeStatus = "draft"
	SchemeSubmitted SchemeStatus = "submitted"
	SchemeReturned  SchemeStatus = "returned"
	SchemeApproved  SchemeStatus = "approved"
)

type SchemeRenewal string

const (
	RenewalNone          SchemeRenewal = "none"
	RenewalYearly        SchemeRenewal = "yearly"
	RenewalWhileEligible SchemeRenewal = "while_eligible"
)

var SchemeRenewals = []SchemeRenewal{RenewalNone, RenewalYearly, RenewalWhileEligible}

// SchemeRule is one eligibility condition, such as CGPA at least 3.6. A
// student qualifies when every rule of the scheme holds.
type SchemeRule struct {
	Field string `json:"field"`
	Op    string `json:"op"`
	Value string `json:"value"`
}

var (
	SchemeRuleFields = []string{"cgpa", "level", "faculty", "programme", "category", "gender"}
	SchemeRuleOps    = []string{"gte", "lte", "eq"}
)

// ScholarshipScheme takes an amount off named fees for the students it
// covers, within a yearly budget, funded by the university or a sponsor.
// The Bursar drafts it and the Vice-Chancellor approves it before anyone is
// awarded; once approved it never changes.
type ScholarshipScheme struct {
	ID                int64                 `json:"id"`
	AcademicYearID    int64                 `json:"academic_year_id"`
	Code              string                `json:"code"`
	Name              string                `json:"name"`
	Kind              SchemeKind            `json:"kind"`
	Value             int64                 `json:"value"`
	Covers            db.JSON[[]string]     `json:"covers"`
	CoversPenalties   bool                  `json:"covers_penalties"`
	Conditions        db.JSON[[]SchemeRule] `json:"rules" db:"rules"`
	Renewal           SchemeRenewal         `json:"renewal"`
	BudgetCap         int64                 `json:"budget_cap"`
	Sponsor           *string               `json:"sponsor"`
	Status            SchemeStatus          `json:"status" db:",default"`
	ApprovalRequestID *int64                `json:"approval_request_id"`
	CreatedByID       int64                 `json:"created_by_id"`
	CreatedAt         time.Time             `json:"created_at"`
	UpdatedAt         time.Time             `json:"updated_at"`

	AcademicYear *AcademicYear `json:"academic_year,omitzero" model:"belongs_to"`
}

func (s ScholarshipScheme) Editable() bool {
	return s.Status == SchemeDraft || s.Status == SchemeReturned
}
