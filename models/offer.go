package models

import "time"

type OfferKind string

const (
	OfferPlace    OfferKind = "place"
	OfferWaitlist OfferKind = "waitlist"
)

type OfferStatus string

const (
	OfferPending  OfferStatus = "pending"
	OfferAccepted OfferStatus = "accepted"
	OfferDeclined OfferStatus = "declined"
	OfferLapsed   OfferStatus = "lapsed"
)

// Offer is a place an admitted applicant can take until ExpiresAt. Paying
// the intake's acceptance fee accepts it; an offer left unpaid lapses.
type Offer struct {
	ID            int64       `json:"id"`
	ApplicationID int64       `json:"application_id"`
	ProgrammeID   int64       `json:"programme_id"`
	Kind          OfferKind   `json:"kind"`
	Status        OfferStatus `json:"status" db:",default"`
	ExpiresAt     time.Time   `json:"expires_at"`
	PaymentID     *int64      `json:"payment_id"`
	AcceptedAt    *time.Time  `json:"accepted_at"`
	DeclinedAt    *time.Time  `json:"declined_at"`
	DeclineReason *string     `json:"decline_reason"`
	LapsedAt      *time.Time  `json:"lapsed_at"`
	ReleasedAt    *time.Time  `json:"released_at"`
	ReleasedByID  *int64      `json:"released_by_id"`
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`

	Payment     *Payment     `json:"payment,omitzero" model:"belongs_to"`
	Application *Application `json:"application,omitzero" model:"belongs_to"`
	Programme   *Programme   `json:"programme,omitzero" model:"belongs_to"`
}
