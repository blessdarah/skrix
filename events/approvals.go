package events

import "app/models"

// ApprovalChanged is dispatched whenever an approval request is submitted,
// moves a step, is returned or finishes, so the record it is about can
// follow, such as a curriculum becoming approved.
type ApprovalChanged struct {
	RequestID   int64
	SubjectType string
	SubjectID   int64
	Status      models.ApprovalStatus
}

// AtDispatch runs every listener inside the engine's transaction, so a
// record never shows a state its approval request doesn't have.
func (ApprovalChanged) AtDispatch() bool {
	return true
}
