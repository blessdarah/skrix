package admissions

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/approvals"
	"app/audit"
	"app/events"
	"app/models"
	"app/uploads"
)

// CorrectionChain is who approves a change to an applicant's name or date of
// birth: the Registrar, never the officer who checked the documents.
func CorrectionChain() []models.ApprovalStep {
	return []models.ApprovalStep{{Label: "Registrar", RoleKey: "registrar", ScopeType: models.ScopeUniversity}}
}

// RequestLink is a request's page in the staff inbox.
func RequestLink(request models.HelpRequest) string {
	return fmt.Sprintf("/staff/students/requests/%d", request.ID)
}

// SendCorrection sends a correction the officer has checked against the
// applicant's documents for approval, with the note that goes on the record.
// Nothing on the record changes until it is approved, and the applicant
// still sees the request as in review.
func SendCorrection(r *web.Request, request models.HelpRequest, note string) error {
	if note = strings.TrimSpace(note); note == "" {
		return invalid("record_note", "Write the note that goes on the record.")
	}
	staff := models.CurrentUser(r)

	return db.Transaction(r, func(ctx context.Context) error {
		current, err := model.Query[models.HelpRequest]().With("user", "application").WhereEq("id", request.ID).LockForUpdate().Sole(ctx)
		if err != nil {
			return err
		}
		if current.Kind != models.HelpCorrection || current.Field == nil || current.RequestedValue == nil {
			return auth.Deny("Only a correction changes the record.")
		}
		switch current.Status {
		case models.HelpResolved:
			return auth.Deny("This request is resolved and can't change.")
		case models.HelpAwaiting:
			return auth.Deny("This correction is already waiting for approval.")
		case models.HelpNeedsInfo:
			return auth.Deny("The applicant still owes you information. Wait for their reply first.")
		}
		if recordValue(current) == *current.RequestedValue {
			return invalid("record_note", "The record already says this.")
		}

		tx := r.WithContext(ctx)
		link := RequestLink(current)
		approval, err := approvals.Submit(tx, approvals.Submission{
			SubjectType: models.HelpRequestSubject,
			SubjectID:   current.ID,
			Title:       fmt.Sprintf("%s correction · %s, %s", fieldLabel(*current.Field), current.User.Name, deref(current.Number)),
			Link:        &link,
			Chain:       CorrectionChain(),
		}, &note)
		if err != nil {
			return err
		}
		before := current
		values := db.Values{
			"status": models.HelpAwaiting, "checked_by_id": staff.ID, "record_note": note, "approval_request_id": approval.ID,
		}
		if current.AssignedToID == nil {
			values["assigned_to_id"] = staff.ID
		}
		if err := model.Update(ctx, &current, values); err != nil {
			return err
		}
		event := models.HelpAwaiting
		if err := addMessage(ctx, current.ID, staff.ID, true, "", nil, &event); err != nil {
			return err
		}

		return audit.Record(tx, audit.Entry{
			Action: "help_request.sent_for_approval", Subject: &audit.Subject{Type: models.HelpRequestSubject, ID: current.ID},
			Before: map[string]any{"status": before.Status},
			After:  map[string]any{"status": current.Status, "record_note": note, "approval_request_id": approval.ID},
		})
	})
}

// SyncCorrection follows a correction's approval request. Once approved,
// the record takes the corrected value, the request is resolved and the
// applicant is told; sent back, it returns to the officer with the reason.
func SyncCorrection(ctx context.Context, e events.ApprovalChanged) error {
	if e.Status != models.ApprovalApproved && e.Status != models.ApprovalReturned {
		return nil
	}
	request, err := model.Query[models.HelpRequest]().With("user", "application").
		WhereEq("id", e.SubjectID).WhereEq("approval_request_id", e.RequestID).WhereEq("status", models.HelpAwaiting).
		LockForUpdate().First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	decision, err := model.Query[models.ApprovalAction]().With("actor").
		WhereEq("approval_request_id", e.RequestID).OrderByDesc("id").First(ctx)
	if err != nil {
		return err
	}
	subject := &audit.Subject{Type: models.HelpRequestSubject, ID: request.ID}

	if e.Status == models.ApprovalReturned {
		if err := model.Update(ctx, &request, db.Values{"status": models.HelpInReview}); err != nil {
			return err
		}
		event := models.HelpSentBack
		if err := addMessage(ctx, request.ID, decision.ActorID, true, deref(decision.Comment), nil, &event); err != nil {
			return err
		}

		return audit.System(ctx, audit.Entry{
			Actor: decision.Actor, Action: "help_request.sent_back", Subject: subject,
			Before: map[string]any{"status": models.HelpAwaiting}, After: map[string]any{"status": request.Status, "reason": decision.Comment},
		})
	}

	field, was, corrected := *request.Field, recordValue(request), *request.RequestedValue
	switch field {
	case "name":
		err = model.Update(ctx, request.User, db.Values{"name": corrected})
	case "date_of_birth":
		var day date.Date
		if day, err = date.Parse(corrected); err == nil {
			err = model.Update(ctx, request.Application, db.Values{"date_of_birth": day})
		}
	}
	if err != nil {
		return err
	}
	now := date.Now(ctx)
	if err := model.Update(ctx, &request, db.Values{"status": models.HelpResolved, "resolved_at": now, "corrected_at": now}); err != nil {
		return err
	}
	event := models.HelpCorrected
	if err := addMessage(ctx, request.ID, decision.ActorID, false, "", nil, &event); err != nil {
		return err
	}
	change := map[string]any{"field": field, "was": was, "now": corrected, "note": request.RecordNote, "checked_by_id": request.CheckedByID}
	if err := audit.System(ctx, audit.Entry{
		Actor: decision.Actor, Action: "help_request.corrected", Subject: subject,
		Before: map[string]any{"status": models.HelpAwaiting}, After: change,
	}); err != nil {
		return err
	}
	if err := audit.System(ctx, audit.Entry{
		Actor: decision.Actor, Action: "application.corrected", Subject: &audit.Subject{Type: "application", ID: request.ApplicationID},
		Before: map[string]any{field: was}, After: change,
	}); err != nil {
		return err
	}

	return notifyRequest(ctx, request, request.User, models.HelpCorrected)
}

// recordValue is what the applicant's record says now for the corrected
// field, written the way a correction stores it.
func recordValue(request models.HelpRequest) string {
	if request.Field == nil {
		return ""
	}
	switch *request.Field {
	case "name":
		if request.User != nil {
			return request.User.Name
		}
	case "date_of_birth":
		if request.Application != nil && request.Application.DateOfBirth != nil {
			return request.Application.DateOfBirth.String()
		}
	}

	return ""
}

func fieldLabel(field string) string {
	if field == "date_of_birth" {
		return "Date of birth"
	}

	return "Name"
}

func deref(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}

// CorrectionApproval is the approval request a correction waits on.
func CorrectionApproval(ctx context.Context, request models.HelpRequest) (models.ApprovalRequest, error) {
	if request.Status != models.HelpAwaiting || request.ApprovalRequestID == nil {
		return models.ApprovalRequest{}, auth.Deny("This correction isn't waiting for approval.")
	}

	return model.Find[models.ApprovalRequest](ctx, *request.ApprovalRequestID)
}

// Source is a document on the applicant's file to check a correction
// against, such as the birth certificate they uploaded when applying.
type Source struct {
	Key     string      `json:"key"`
	Label   string      `json:"label"`
	LabelFr string      `json:"label_fr"`
	Status  string      `json:"status"`
	File    *Attachment `json:"file"`
}

// Review is what staff need to check, send or decide a correction.
type Review struct {
	Sources       []Source   `json:"sources"`
	CheckedBy     *string    `json:"checked_by"`
	ApprovedBy    *string    `json:"approved_by"`
	RecordNote    *string    `json:"record_note"`
	SentAt        *time.Time `json:"sent_at"`
	Approvers     []string   `json:"approvers"`
	CanSend       bool       `json:"can_send"`
	CanDecide     bool       `json:"can_decide"`
	OwnCorrection bool       `json:"own_correction"`
}

// correctionSources are the application documents that show a name or a
// date of birth.
var correctionSources = []string{"birth_certificate", "advanced_results", "identity"}

// ReviewCorrection gathers a correction's sources and where its approval
// stands for the staff member looking at it.
func ReviewCorrection(r *web.Request, request models.HelpRequest) (*Review, error) {
	if request.Kind != models.HelpCorrection || request.Field == nil {
		return nil, nil
	}
	user := models.CurrentUser(r)
	review := &Review{RecordNote: request.RecordNote, Sources: []Source{}}
	switch request.Status {
	case models.HelpNew, models.HelpInReview, models.HelpReplied:
		review.CanSend = MayManage(r) == nil
	}

	intake, err := model.Find[models.AdmissionIntake](r, request.Application.AdmissionIntakeID)
	if err != nil {
		return nil, err
	}
	documents, err := model.Query[models.ApplicationDocument]().With("stored_file").
		WhereEq("application_id", request.ApplicationID).WhereIn("key", toAny(correctionSources)).Get(r)
	if err != nil {
		return nil, err
	}
	for _, key := range correctionSources {
		for _, document := range documents {
			if document.Key != key || document.StoredFile == nil {
				continue
			}
			url, err := uploads.SignedURL(r, *document.StoredFile)
			if err != nil {
				return nil, err
			}
			source := Source{
				Key: key, Label: key, Status: string(document.Status),
				File: &Attachment{Name: document.StoredFile.OriginalName, Size: document.StoredFile.Size, URL: url},
			}
			for _, asked := range intake.Documents.V {
				if asked.Key == key {
					source.Label, source.LabelFr = asked.Label, asked.LabelFr
				}
			}
			review.Sources = append(review.Sources, source)
		}
	}

	if request.CheckedByID != nil {
		checker, err := model.Find[models.User](r, *request.CheckedByID)
		if err != nil {
			return nil, err
		}
		review.CheckedBy = &checker.Name
		review.OwnCorrection = checker.ID == user.ID
	}
	if request.Status == models.HelpAwaiting && request.ApprovalRequestID != nil {
		approval, err := model.Find[models.ApprovalRequest](r, *request.ApprovalRequestID)
		if err != nil {
			return nil, err
		}
		review.SentAt = &approval.SubmittedAt
		review.CanDecide = approvals.Decides(r, approval)
		review.OwnCorrection = review.OwnCorrection || approval.SubmittedByID == user.ID
	}

	if request.CorrectedAt != nil && request.ApprovalRequestID != nil {
		decision, err := model.Query[models.ApprovalAction]().With("actor").
			WhereEq("approval_request_id", *request.ApprovalRequestID).WhereEq("action", "approved").OrderByDesc("id").First(r)
		if err != nil && !db.IsNotFound(err) {
			return nil, err
		}
		if decision.Actor != nil {
			review.ApprovedBy = &decision.Actor.Name
		}
	}

	registrars, err := model.Query[models.RoleAssignment]().With("user").
		WhereRaw("role_id = (select id from roles where key = ?)", "registrar").
		Scope(models.ActiveAssignments(date.Now(r))).OrderBy("starts_at").Get(r)
	if err != nil {
		return nil, err
	}
	review.Approvers = []string{}
	for _, a := range registrars {
		if a.User != nil && a.UserID != user.ID && (request.CheckedByID == nil || a.UserID != *request.CheckedByID) {
			review.Approvers = append(review.Approvers, a.User.Name)
		}
	}

	return review, nil
}

func toAny(keys []string) []any {
	values := make([]any, len(keys))
	for i, key := range keys {
		values[i] = key
	}

	return values
}
