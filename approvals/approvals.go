// Package approvals moves records such as curricula, marks sheets and
// refunds through a chain of approvers. Every module reuses it, and the
// staff Inbox reads from it.
package approvals

import (
	"context"
	"errors"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/audit"
	"app/events"
	"app/models"
)

type Submission struct {
	SubjectType string
	SubjectID   int64
	Title       string
	Link        *string
	Chain       []models.ApprovalStep
}

var ErrEmptyChain = errors.New("approvals: a chain needs at least one step")

// Submit starts a request at the chain's first step.
func Submit(r *web.Request, submission Submission, comment *string) (models.ApprovalRequest, error) {
	if len(submission.Chain) == 0 {
		return models.ApprovalRequest{}, ErrEmptyChain
	}

	user := r.User[models.User]()
	request := models.ApprovalRequest{
		SubjectType:   submission.SubjectType,
		SubjectID:     submission.SubjectID,
		Title:         submission.Title,
		Link:          submission.Link,
		Chain:         db.NewJSON(submission.Chain),
		Status:        models.ApprovalPending,
		SubmittedByID: user.ID,
		SubmittedAt:   date.Now(r),
	}
	waitOn(&request, 0)

	err := db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &request); err != nil {
			return err
		}

		if err := record(ctx, &request, "submitted", user, nil, comment); err != nil {
			return err
		}

		return changed(ctx, request)
	})
	if err != nil {
		return request, err
	}

	return request, audit.Record(r, audit.Entry{Action: "approval.submitted", Subject: subject(request), After: request})
}

// Approve records the current step's decision and moves to the next step,
// or finishes the request at the last one. The approver must hold the step's
// role at its scope, and may not be the submitter or an earlier approver.
func Approve(r *web.Request, request *models.ApprovalRequest, comment *string) error {
	user := r.User[models.User]()

	assignment, err := decider(r, user, request)
	if err != nil {
		return err
	}
	if err := auth.Authorize(r, access.MayApprove(access.Duties{EnteredByID: request.SubmittedByID}, assignment)); err != nil {
		return err
	}

	before := *request
	step := request.CurrentStep
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := lock(ctx, request); err != nil {
			return err
		}

		signed, err := signers(ctx, request.ID)
		if err != nil {
			return err
		}
		if slices.Contains(signed, user.ID) || (assignment.ActingForID != nil && slices.Contains(signed, *assignment.ActingForID)) {
			return auth.Deny("You already approved an earlier step, so someone else must approve this one.")
		}

		if step+1 < len(request.Chain.V) {
			waitOn(request, step+1)
		} else {
			request.Status = models.ApprovalApproved
			request.DecidedAt = new(date.Now(ctx))
			waitOn(request, -1)
		}
		if err := model.Save(ctx, request); err != nil {
			return err
		}

		if err := recordAt(ctx, request.ID, step, "approved", user, assignment, comment); err != nil {
			return err
		}

		return changed(ctx, *request)
	})
	if err != nil {
		return err
	}

	return audit.Record(r, audit.Entry{Action: "approval.approved", Subject: subject(*request), Before: before, After: *request})
}

// Return sends the request back to the submitter with the reason.
func Return(r *web.Request, request *models.ApprovalRequest, comment string) error {
	user := r.User[models.User]()

	assignment, err := decider(r, user, request)
	if err != nil {
		return err
	}

	before := *request
	step := request.CurrentStep
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := lock(ctx, request); err != nil {
			return err
		}

		request.Status = models.ApprovalReturned
		waitOn(request, -1)
		if err := model.Save(ctx, request); err != nil {
			return err
		}

		if err := recordAt(ctx, request.ID, step, "returned", user, assignment, &comment); err != nil {
			return err
		}

		return changed(ctx, *request)
	})
	if err != nil {
		return err
	}

	return audit.Record(r, audit.Entry{Action: "approval.returned", Subject: subject(*request), Before: before, After: *request})
}

// Resubmit starts a returned request again from the first step, once the
// submitter has made the changes asked for.
func Resubmit(r *web.Request, request *models.ApprovalRequest, comment *string) error {
	user := r.User[models.User]()
	if request.SubmittedByID != user.ID {
		return auth.DenyAsNotFound()
	}
	if request.Status != models.ApprovalReturned {
		return auth.Deny("Only a returned request can be submitted again.")
	}

	before := *request
	err := db.Transaction(r, func(ctx context.Context) error {
		if err := lock(ctx, request); err != nil {
			return err
		}

		request.Status = models.ApprovalPending
		request.SubmittedAt = date.Now(ctx)
		waitOn(request, 0)
		if err := model.Save(ctx, request); err != nil {
			return err
		}

		if err := recordAt(ctx, request.ID, 0, "resubmitted", user, nil, comment); err != nil {
			return err
		}

		return changed(ctx, *request)
	})
	if err != nil {
		return err
	}

	return audit.Record(r, audit.Entry{Action: "approval.resubmitted", Subject: subject(*request), Before: before, After: *request})
}

// Waiting returns the pending requests whose current step one of the user's
// roles decides, oldest first, for the Inbox.
func Waiting(r *web.Request, user *models.User) ([]models.ApprovalRequest, error) {
	assignments, err := access.Assignments(r, user)
	if err != nil || len(assignments) == 0 {
		return nil, err
	}

	return model.Query[models.ApprovalRequest]().
		With("submitted_by").
		WhereEq("status", models.ApprovalPending).
		WhereGroup(func(q *model.Builder[models.ApprovalRequest]) *model.Builder[models.ApprovalRequest] {
			for _, a := range assignments {
				q = q.OrWhereGroup(func(q *model.Builder[models.ApprovalRequest]) *model.Builder[models.ApprovalRequest] {
					q = q.WhereEq("waiting_role_key", a.Role.Key).WhereEq("waiting_scope_type", a.ScopeType)
					if a.ScopeID == nil {
						return q.WhereNull("waiting_scope_id")
					}
					return q.WhereGroup(func(q *model.Builder[models.ApprovalRequest]) *model.Builder[models.ApprovalRequest] {
						return q.WhereNull("waiting_scope_id").OrWhereEq("waiting_scope_id", *a.ScopeID)
					})
				})
			}
			return q
		}).
		OrderBy("submitted_at").
		OrderBy("id").
		Get(r)
}

// decider finds the user's current assignment that decides the request's
// current step, preferring the role they are acting under.
func decider(r *web.Request, user *models.User, request *models.ApprovalRequest) (*models.RoleAssignment, error) {
	if request.Status != models.ApprovalPending {
		return nil, auth.Deny("This request has already been decided.")
	}

	step := request.Step()
	if step == nil {
		return nil, auth.Deny("This request has no step waiting for a decision.")
	}

	active, err := access.Active(r)
	if err != nil {
		return nil, err
	}
	if active != nil && decides(*active, *step) {
		return active, nil
	}

	assignments, err := access.Assignments(r, user)
	if err != nil {
		return nil, err
	}
	for i := range assignments {
		if decides(assignments[i], *step) {
			return &assignments[i], nil
		}
	}

	return nil, auth.DenyAsNotFound()
}

func decides(assignment models.RoleAssignment, step models.ApprovalStep) bool {
	if assignment.Role == nil || assignment.Role.Key != step.RoleKey || assignment.ScopeType != step.ScopeType {
		return false
	}

	return step.ScopeID == nil || (assignment.ScopeID != nil && *assignment.ScopeID == *step.ScopeID)
}

// waitOn points the request at a step of its chain. A step outside the
// chain means nobody is waiting: the request was decided or returned, and it
// keeps the step it stopped at.
func waitOn(request *models.ApprovalRequest, step int) {
	if step < 0 || step >= len(request.Chain.V) {
		request.WaitingRoleKey, request.WaitingScopeType, request.WaitingScopeID = nil, nil, nil
		return
	}

	next := request.Chain.V[step]
	request.CurrentStep = step
	request.WaitingRoleKey = &next.RoleKey
	request.WaitingScopeType = &next.ScopeType
	request.WaitingScopeID = next.ScopeID
}

// lock holds the request's row for the rest of the transaction and checks
// nobody decided it since it was read, so two decisions sent together can't
// both act on the same step.
func lock(ctx context.Context, request *models.ApprovalRequest) error {
	current, err := model.Query[models.ApprovalRequest]().WhereEq("id", request.ID).LockForUpdate().Sole(ctx)
	if err != nil {
		return err
	}
	if current.Status != request.Status || current.CurrentStep != request.CurrentStep {
		return auth.Deny("This request changed while you were deciding. Reload it and try again.")
	}

	return nil
}

// signers are everyone who has approved a step of the request, including
// the people a delegate approved on behalf of.
func signers(ctx context.Context, requestID int64) ([]int64, error) {
	actions, err := model.Query[models.ApprovalAction]().
		WhereEq("approval_request_id", requestID).
		WhereEq("action", "approved").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, 0, len(actions)*2)
	for _, action := range actions {
		ids = append(ids, action.ActorID)
		if action.ActingForID != nil {
			ids = append(ids, *action.ActingForID)
		}
	}

	return ids, nil
}

func record(ctx context.Context, request *models.ApprovalRequest, action string, user *models.User, assignment *models.RoleAssignment, comment *string) error {
	return recordAt(ctx, request.ID, request.CurrentStep, action, user, assignment, comment)
}

func recordAt(ctx context.Context, requestID int64, step int, action string, user *models.User, assignment *models.RoleAssignment, comment *string) error {
	entry := models.ApprovalAction{ApprovalRequestID: requestID, Step: step, Action: action, ActorID: user.ID, Comment: comment}
	if assignment != nil {
		entry.RoleAssignmentID = &assignment.ID
		entry.ActingForID = assignment.ActingForID
	}

	return model.Create(ctx, &entry)
}

func changed(ctx context.Context, request models.ApprovalRequest) error {
	return event.Dispatch(ctx, events.ApprovalChanged{
		RequestID:   request.ID,
		SubjectType: request.SubjectType,
		SubjectID:   request.SubjectID,
		Status:      request.Status,
	})
}

func subject(request models.ApprovalRequest) *audit.Subject {
	return &audit.Subject{Type: "approval_request", ID: request.ID}
}

// Decides is whether the user may approve or return the request now: they
// hold the role its current step waits on, and didn't submit it.
func Decides(r *web.Request, request models.ApprovalRequest) bool {
	user := r.User[models.User]()
	if user == nil || user.ID == request.SubmittedByID {
		return false
	}
	_, err := decider(r, user, &request)

	return err == nil
}
