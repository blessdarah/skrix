package listeners

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

// SyncCurriculum keeps a curriculum's status in step with its approval
// request.
func SyncCurriculum(ctx context.Context, e events.ApprovalChanged) error {
	if e.SubjectType != models.CurriculumSubject {
		return nil
	}

	status := map[models.ApprovalStatus]models.CurriculumStatus{
		models.ApprovalPending:  models.CurriculumSubmitted,
		models.ApprovalReturned: models.CurriculumReturned,
		models.ApprovalApproved: models.CurriculumApproved,
	}[e.Status]
	if status == "" {
		return nil
	}

	// Only the curriculum's own request moves it, and a published one never
	// changes, so a stale duplicate request can't reopen it.
	_, err := model.Query[models.Curriculum]().
		WhereEq("id", e.SubjectID).
		WhereNe("status", models.CurriculumPublished).
		WhereGroup(func(q *model.Builder[models.Curriculum]) *model.Builder[models.Curriculum] {
			return q.WhereNull("approval_request_id").OrWhereEq("approval_request_id", e.RequestID)
		}).
		Update(ctx, db.Values{"status": status, "approval_request_id": e.RequestID})

	return err
}

// SyncFeeStructure keeps a fee structure's status in step with its approval
// request.
func SyncFeeStructure(ctx context.Context, e events.ApprovalChanged) error {
	if e.SubjectType != models.FeeStructureSubject {
		return nil
	}

	status := map[models.ApprovalStatus]models.FeeStructureStatus{
		models.ApprovalPending:  models.FeeStructureSubmitted,
		models.ApprovalReturned: models.FeeStructureReturned,
		models.ApprovalApproved: models.FeeStructureApproved,
	}[e.Status]
	if status == "" {
		return nil
	}

	// Only the structure's own request moves it, and an approved one never
	// changes, so a stale duplicate request can't reopen it.
	_, err := model.Query[models.FeeStructure]().
		WhereEq("id", e.SubjectID).
		WhereNe("status", models.FeeStructureApproved).
		WhereGroup(func(q *model.Builder[models.FeeStructure]) *model.Builder[models.FeeStructure] {
			return q.WhereNull("approval_request_id").OrWhereEq("approval_request_id", e.RequestID)
		}).
		Update(ctx, db.Values{"status": status, "approval_request_id": e.RequestID})

	return err
}
