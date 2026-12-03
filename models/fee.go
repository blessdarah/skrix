package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// FeeStructureSubject is how approval requests name a fee structure.
const FeeStructureSubject = "fee_structure"

type FeeStructureStatus string

const (
	FeeStructureDraft     FeeStructureStatus = "draft"
	FeeStructureSubmitted FeeStructureStatus = "submitted"
	FeeStructureReturned  FeeStructureStatus = "returned"
	FeeStructureApproved  FeeStructureStatus = "approved"
)

// HoldBlock is something a student with an unpaid balance past the grace
// period can't do.
type HoldBlock string

const (
	HoldRegistration HoldBlock = "registration"
	HoldResults      HoldBlock = "results"
	HoldTranscripts  HoldBlock = "transcripts"
	HoldExams        HoldBlock = "exams"
	HoldHalls        HoldBlock = "halls"
)

var HoldBlocks = []HoldBlock{HoldRegistration, HoldResults, HoldTranscripts, HoldExams, HoldHalls}

// FeeStructure prices a set of programme levels for one academic year, for
// each student category, with its instalment plan, late penalty and holds.
// The Bursar drafts it and the Vice-Chancellor approves it; once approved it
// never changes.
type FeeStructure struct {
	ID                int64                `json:"id"`
	AcademicYearID    int64                `json:"academic_year_id"`
	FacultyID         *int64               `json:"faculty_id"`
	Code              string               `json:"code"`
	Name              string               `json:"name"`
	Status            FeeStructureStatus   `json:"status" db:",default"`
	PenaltyAmount     int64                `json:"penalty_amount" db:",default"`
	PenaltyKind       string               `json:"penalty_kind" db:",default"`
	PenaltyAfterDays  int16                `json:"penalty_after_days" db:",default"`
	PenaltyPer        string               `json:"penalty_per" db:",default"`
	HoldGraceDays     int16                `json:"hold_grace_days" db:",default"`
	HoldMinBalance    int64                `json:"hold_min_balance" db:",default"`
	HoldBlocks        db.JSON[[]HoldBlock] `json:"hold_blocks" db:",default"`
	InvoicesOn        *date.Date           `json:"invoices_on"`
	CopiedFromID      *int64               `json:"copied_from_id"`
	ApprovalRequestID *int64               `json:"approval_request_id"`
	CreatedByID       int64                `json:"created_by_id"`
	CreatedAt         time.Time            `json:"created_at"`
	UpdatedAt         time.Time            `json:"updated_at"`

	AcademicYear *AcademicYear   `json:"academic_year,omitzero" model:"belongs_to"`
	Faculty      *Faculty        `json:"faculty,omitzero" model:"belongs_to"`
	CreatedBy    *User           `json:"created_by,omitzero" model:"belongs_to"`
	CopiedFrom   *FeeStructure   `json:"copied_from,omitzero" model:"belongs_to,foreign_key=copied_from_id"`
	Items        []FeeItem       `json:"items,omitzero" model:"has_many"`
	Instalments  []FeeInstalment `json:"instalments,omitzero" model:"has_many"`
	Coverages    []FeeCoverage   `json:"coverages,omitzero" model:"has_many"`
}

// Editable reports whether the structure may still change: before it is
// submitted, or once it is returned.
func (s FeeStructure) Editable() bool {
	return s.Status == FeeStructureDraft || s.Status == FeeStructureReturned
}

// FeeItem is one charge, priced for Cameroonian, CEMAC and international
// students. Optional items, such as the hall fee, are billed only to those
// who take them; an item limited to some programmes is billed only to them.
type FeeItem struct {
	ID                  int64            `json:"id"`
	FeeStructureID      int64            `json:"fee_structure_id"`
	Name                string           `json:"name"`
	Note                *string          `json:"note"`
	AmountNational      int64            `json:"amount_national"`
	AmountCEMAC         int64            `json:"amount_cemac" db:"amount_cemac"`
	AmountInternational int64            `json:"amount_international"`
	Optional            bool             `json:"optional" db:",default"`
	OnlyProgrammeIDs    db.JSON[[]int64] `json:"only_programme_ids" db:"only_programme_ids,default"`
	Position            int16            `json:"position"`
}

// FeeInstalment is one share of the required total, due by a date.
type FeeInstalment struct {
	ID             int64     `json:"id"`
	FeeStructureID int64     `json:"fee_structure_id"`
	Name           string    `json:"name"`
	Share          int16     `json:"share"`
	DueOn          date.Date `json:"due_on"`
	Position       int16     `json:"position"`
}

// FeeCoverage is one programme level a structure prices.
type FeeCoverage struct {
	ID             int64 `json:"id"`
	FeeStructureID int64 `json:"fee_structure_id"`
	ProgrammeID    int64 `json:"programme_id"`
	Level          int16 `json:"level"`

	Programme *Programme `json:"programme,omitzero" model:"belongs_to"`
}
