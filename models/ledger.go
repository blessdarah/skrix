package models

import (
	"time"

	"go.laravel.com/date"
)

type InvoiceStatus string

const (
	InvoiceOpen InvoiceStatus = "open"
	InvoiceVoid InvoiceStatus = "void"
)

// Category is the student category a fee is priced for.
type Category string

const (
	CategoryNational      Category = "national"
	CategoryCEMAC         Category = "cemac"
	CategoryInternational Category = "international"
)

var Categories = []Category{CategoryNational, CategoryCEMAC, CategoryInternational}

// Invoice is what one person owes for an academic year under a fee
// structure, split into lines that fall due with each instalment.
type Invoice struct {
	ID             int64         `json:"id"`
	Number         string        `json:"number"`
	UserID         int64         `json:"user_id"`
	AcademicYearID int64         `json:"academic_year_id"`
	FeeStructureID *int64        `json:"fee_structure_id"`
	ProgrammeID    *int64        `json:"programme_id"`
	Level          *int16        `json:"level"`
	Category       Category      `json:"category"`
	Status         InvoiceStatus `json:"status" db:",default"`
	IssuedOn       date.Date     `json:"issued_on"`
	IssuedByID     *int64        `json:"issued_by_id"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`

	User         *User         `json:"user,omitzero" model:"belongs_to"`
	AcademicYear *AcademicYear `json:"academic_year,omitzero" model:"belongs_to"`
	FeeStructure *FeeStructure `json:"fee_structure,omitzero" model:"belongs_to"`
	Programme    *Programme    `json:"programme,omitzero" model:"belongs_to"`
	Lines        []InvoiceLine `json:"lines,omitzero" model:"has_many"`
}

type LineKind string

const (
	LineCharge   LineKind = "charge"
	LineDiscount LineKind = "discount"
	LinePenalty  LineKind = "penalty"
)

// InvoiceLine is one amount due by a date: an instalment's share of the
// fees, a discount from a scholarship, or a late penalty.
type InvoiceLine struct {
	ID        int64     `json:"id"`
	InvoiceID int64     `json:"invoice_id"`
	Label     string    `json:"label"`
	Note      *string   `json:"note"`
	Kind      LineKind  `json:"kind" db:",default"`
	Amount    int64     `json:"amount"`
	DueOn     date.Date `json:"due_on"`
	Position  int16     `json:"position"`

	ScholarshipAwardID *int64 `json:"scholarship_award_id"`
}

type PaymentChannel string

const (
	ChannelMTN    PaymentChannel = "mtn_momo"
	ChannelOrange PaymentChannel = "orange_money"
	ChannelBank   PaymentChannel = "bank"
	ChannelCash   PaymentChannel = "cash"
)

var PaymentChannels = []PaymentChannel{ChannelMTN, ChannelOrange, ChannelBank, ChannelCash}

type PaymentStatus string

const (
	PaymentPending   PaymentStatus = "pending"
	PaymentSucceeded PaymentStatus = "succeeded"
	PaymentFailed    PaymentStatus = "failed"
	PaymentExpired   PaymentStatus = "expired"
)

// Payment is money a person sent through a channel. Only a succeeded
// payment reaches the ledger; its number is the receipt number.
type Payment struct {
	ID            int64          `json:"id"`
	Number        string         `json:"number"`
	UserID        int64          `json:"user_id"`
	Amount        int64          `json:"amount"`
	Channel       PaymentChannel `json:"channel"`
	Reference     *string        `json:"reference"`
	Status        PaymentStatus  `json:"status" db:",default"`
	PaidAt        *time.Time     `json:"paid_at"`
	RecordedByID  *int64         `json:"recorded_by_id"`
	Phone         *string        `json:"phone"`
	Purpose       *string        `json:"purpose"`
	FailureReason *string        `json:"failure_reason"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

type EntryKind string

const (
	EntryCharge     EntryKind = "charge"
	EntryPayment    EntryKind = "payment"
	EntryAdjustment EntryKind = "adjustment"
	EntryRefund     EntryKind = "refund"
)

// LedgerEntry moves a person's balance: positive amounts are owed, negative
// ones are paid or credited. Entries are never changed or deleted.
type LedgerEntry struct {
	ID            int64     `json:"id"`
	UserID        int64     `json:"user_id"`
	Kind          EntryKind `json:"kind"`
	Amount        int64     `json:"amount"`
	InvoiceID     *int64    `json:"invoice_id"`
	InvoiceLineID *int64    `json:"invoice_line_id"`
	PaymentID     *int64    `json:"payment_id"`
	Memo          *string   `json:"memo"`
	CreatedByID   *int64    `json:"created_by_id"`
	PostedAt      time.Time `json:"posted_at"`
}

type SlipStatus string

const (
	SlipPending   SlipStatus = "pending"
	SlipConfirmed SlipStatus = "confirmed"
	SlipRejected  SlipStatus = "rejected"
	SlipWithdrawn SlipStatus = "withdrawn"
)

// BankSlip is proof of a payment made at a bank counter. Its payment stays
// pending until the bursary finds it on the bank statement and confirms it.
type BankSlip struct {
	ID           int64      `json:"id"`
	UserID       int64      `json:"user_id"`
	PaymentID    int64      `json:"payment_id"`
	StoredFileID int64      `json:"stored_file_id"`
	Bank         string     `json:"bank"`
	SlipNumber   string     `json:"slip_number"`
	PaidOn       date.Date  `json:"paid_on"`
	Status       SlipStatus `json:"status" db:",default"`
	ReviewedByID *int64     `json:"reviewed_by_id"`
	ReviewedAt   *time.Time `json:"reviewed_at"`
	RejectReason *string    `json:"reject_reason"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`

	User       *User       `json:"user,omitzero" model:"belongs_to"`
	Payment    *Payment    `json:"payment,omitzero" model:"belongs_to"`
	StoredFile *StoredFile `json:"stored_file,omitzero" model:"belongs_to"`
	ReviewedBy *User       `json:"reviewed_by,omitzero" model:"belongs_to,foreign_key=reviewed_by_id"`
}
