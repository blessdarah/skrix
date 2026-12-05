package models

import (
	"time"

	"go.laravel.com/date"
)

const HelpRequestSubject = "help_request"

type HelpKind string

const (
	HelpCorrection HelpKind = "correction"
	HelpPayment    HelpKind = "payment"
	HelpDocument   HelpKind = "document"
	HelpOther      HelpKind = "other"
)

var HelpKinds = []HelpKind{HelpCorrection, HelpPayment, HelpDocument, HelpOther}

type HelpStatus string

const (
	HelpNew       HelpStatus = "new"
	HelpInReview  HelpStatus = "in_review"
	HelpNeedsInfo HelpStatus = "needs_info"
	HelpReplied   HelpStatus = "replied"
	HelpResolved  HelpStatus = "resolved"
)

// HelpOpen is every status admissions still has to act on or wait for.
var HelpOpen = []HelpStatus{HelpNew, HelpInReview, HelpNeedsInfo, HelpReplied}

// HelpRequest is a question or correction an applicant sent admissions about
// one application. ReplyBy is when admissions owes an answer; InfoDueOn is
// when the applicant owes one while it needs more information.
type HelpRequest struct {
	ID             int64      `json:"id"`
	Number         *string    `json:"number"`
	UserID         int64      `json:"user_id"`
	ApplicationID  int64      `json:"application_id"`
	Kind           HelpKind   `json:"kind"`
	Subject        string     `json:"subject"`
	Field          *string    `json:"field"`
	CurrentValue   *string    `json:"current_value"`
	RequestedValue *string    `json:"requested_value"`
	Status         HelpStatus `json:"status" db:",default"`
	AssignedToID   *int64     `json:"assigned_to_id"`
	ReplyBy        date.Date  `json:"reply_by"`
	InfoDueOn      *date.Date `json:"info_due_on"`
	ResolvedAt     *time.Time `json:"resolved_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	User        *User         `json:"user,omitzero" model:"belongs_to"`
	Application *Application  `json:"application,omitzero" model:"belongs_to"`
	AssignedTo  *User         `json:"assigned_to,omitzero" model:"belongs_to,foreign_key=assigned_to_id"`
	Messages    []HelpMessage `json:"messages,omitzero" model:"has_many"`
}

// HelpMessage is one entry in a request's conversation: a message, a
// staff-only note, or a status change (Event) with or without words.
type HelpMessage struct {
	ID            int64       `json:"id"`
	HelpRequestID int64       `json:"help_request_id"`
	AuthorID      int64       `json:"author_id"`
	Internal      bool        `json:"internal" db:",default"`
	Body          *string     `json:"body"`
	StoredFileID  *int64      `json:"stored_file_id"`
	Event         *HelpStatus `json:"event"`
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`

	Author     *User       `json:"author,omitzero" model:"belongs_to,foreign_key=author_id"`
	StoredFile *StoredFile `json:"stored_file,omitzero" model:"belongs_to"`
}
