package models

import "time"

type LetterKind string

const (
	LetterOffer       LetterKind = "offer"
	LetterWaitlist    LetterKind = "waitlist"
	LetterNotAdmitted LetterKind = "not_admitted"
)

// LetterKinds is the letter each published outcome gets.
var LetterKinds = map[ApplicationStatus]LetterKind{
	ApplicationAdmitted:    LetterOffer,
	ApplicationWaitlisted:  LetterWaitlist,
	ApplicationNotAdmitted: LetterNotAdmitted,
}

// DecisionLetter is the letter an applicant was sent about their outcome.
type DecisionLetter struct {
	ID               int64      `json:"id"`
	ApplicationID    int64      `json:"application_id"`
	AdmissionListID  int64      `json:"admission_list_id"`
	Kind             LetterKind `json:"kind"`
	Locale           string     `json:"locale"`
	Reference        string     `json:"reference"`
	VerificationCode string     `json:"verification_code"`
	Emailed          bool       `json:"emailed" db:",default"`
	Texted           bool       `json:"texted" db:",default"`
	SentByID         int64      `json:"sent_by_id"`
	SentAt           time.Time  `json:"sent_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}
