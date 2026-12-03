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

type NominationStatus string

const (
	NominationPending NominationStatus = "pending"
	NominationDecided NominationStatus = "decided"
)

// ScholarshipNomination is a batch of students a Dean or the Bursar puts
// forward for a scheme. The Bursar approves some or all of them within the
// budget; the rest go back.
type ScholarshipNomination struct {
	ID                  int64            `json:"id"`
	ScholarshipSchemeID int64            `json:"scholarship_scheme_id"`
	NominatedByID       int64            `json:"nominated_by_id"`
	Note                *string          `json:"note"`
	Status              NominationStatus `json:"status" db:",default"`
	DecidedByID         *int64           `json:"decided_by_id"`
	DecidedAt           *time.Time       `json:"decided_at"`
	DecisionComment     *string          `json:"decision_comment"`
	CreatedAt           time.Time        `json:"created_at"`
	UpdatedAt           time.Time        `json:"updated_at"`

	NominatedBy *User              `json:"nominated_by,omitzero" model:"belongs_to"`
	DecidedBy   *User              `json:"decided_by,omitzero" model:"belongs_to"`
	Awards      []ScholarshipAward `json:"awards,omitzero" model:"has_many,foreign_key=scholarship_nomination_id"`
}

type AwardStatus string

const (
	AwardNominated AwardStatus = "nominated"
	AwardApproved  AwardStatus = "approved"
	AwardReturned  AwardStatus = "returned"
	AwardRevoked   AwardStatus = "revoked"
)

// ScholarshipAward is one student's discount under a scheme, against their
// invoice for the scheme's year. It reaches the invoice only once approved.
type ScholarshipAward struct {
	ID                      int64       `json:"id"`
	ScholarshipSchemeID     int64       `json:"scholarship_scheme_id"`
	ScholarshipNominationID *int64      `json:"scholarship_nomination_id"`
	UserID                  int64       `json:"user_id"`
	InvoiceID               int64       `json:"invoice_id"`
	Amount                  int64       `json:"amount"`
	Status                  AwardStatus `json:"status" db:",default"`
	ApprovedByID            *int64      `json:"approved_by_id"`
	ApprovedAt              *time.Time  `json:"approved_at"`
	RevokedByID             *int64      `json:"revoked_by_id"`
	RevokedAt               *time.Time  `json:"revoked_at"`
	RevokeReason            *string     `json:"revoke_reason"`
	CreatedAt               time.Time   `json:"created_at"`
	UpdatedAt               time.Time   `json:"updated_at"`

	User    *User              `json:"user,omitzero" model:"belongs_to"`
	Invoice *Invoice           `json:"invoice,omitzero" model:"belongs_to"`
	Scheme  *ScholarshipScheme `json:"scheme,omitzero" model:"belongs_to,foreign_key=scholarship_scheme_id"`
}
