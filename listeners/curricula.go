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

	_, err := model.Query[models.Curriculum]().
		WhereEq("id", e.SubjectID).
		Update(ctx, db.Values{"status": status, "approval_request_id": e.RequestID})

	return err
}
