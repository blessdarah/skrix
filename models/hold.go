package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

type HoldKind string

const (
	HoldFinancial HoldKind = "financial"
	HoldAcademic  HoldKind = "academic"
)

// Hold stops a person doing the things it blocks until it is lifted. A
// financial hold placed by a fee structure's rules lifts itself once the
// overdue balance is paid; any other hold is lifted by a person, with a
// reason.
type Hold struct {
	ID             int64                `json:"id"`
	UserID         int64                `json:"user_id"`
	Kind           HoldKind             `json:"kind"`
	Reason         string               `json:"reason"`
	Note           *string              `json:"-"`
	Blocks         db.JSON[[]HoldBlock] `json:"blocks"`
	FeeStructureID *int64               `json:"fee_structure_id"`
	PlacedByID     *int64               `json:"placed_by_id"`
	PlacedAt       time.Time            `json:"placed_at" db:",default"`
	ReviewOn       *date.Date           `json:"review_on"`
	LiftedAt       *time.Time           `json:"lifted_at"`
	LiftedByID     *int64               `json:"lifted_by_id"`
	LiftReason     *string              `json:"lift_reason"`
	CreatedAt      time.Time            `json:"created_at"`
	UpdatedAt      time.Time            `json:"updated_at"`
}
