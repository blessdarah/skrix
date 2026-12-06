package admissions

import (
	"context"
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/approvals"
	"app/audit"
	"app/events"
	"app/models"
)

// CapLink is where the Dean reads the programme whose cap they're asked to
// raise.
const CapLink = "/staff/academics/programmes"

// Deans are the faculties' Deans, keyed by faculty, named when places go
// above a programme's cap.
func Deans(ctx context.Context) (map[int64]string, error) {
	holders, err := access.Holders(ctx, "dean", models.ScopeFaculty)
	if err != nil {
		return nil, err
	}
	deans := make(map[int64]string, len(holders))
	for faculty, user := range holders {
		deans[faculty] = user.Name
	}

	return deans, nil
}

// OverCap explains why places go above a programme's approved cap, naming who
// raises it. The programme needs its department and faculty loaded.
func OverCap(programme models.Programme, places int32, deans map[int64]string) string {
	who := "the faculty's Dean"
	if d := programme.Department; d != nil && d.Faculty != nil {
		who = "the Dean of " + d.Faculty.Name
		if name, ok := deans[d.FacultyID]; ok {
			who = fmt.Sprintf("%s (Dean %s)", name, d.Faculty.Code)
		}
	}

	return fmt.Sprintf("%d is above the approved cap of %d. Lower it, or ask %s to raise the cap in Programmes.", places, *programme.ApprovedCap, who)
}

// AboveCap reports whether places go above the programme's approved cap. A
// programme without one takes any number.
func AboveCap(programme models.Programme, places int32) bool {
	return programme.ApprovedCap != nil && places > *programme.ApprovedCap
}

// RequestCap asks the programme's Dean to raise its cap to the number given,
// while setting up an intake. A programme waits on one request at a time.
func RequestCap(r *web.Request, intake models.AdmissionIntake, programmeID int64, requested int32, reason *string) (models.CapRequest, error) {
	var request models.CapRequest
	err := db.Transaction(r, func(ctx context.Context) error {
		programme, err := model.Query[models.Programme]().With("department.faculty").
			WhereEq("id", programmeID).LockForUpdate().First(ctx)
		if db.IsNotFound(err) {
			return invalid("programme_id", "That programme is no longer in the catalogue.")
		} else if err != nil {
			return err
		}
		if programme.ApprovedCap != nil && requested <= *programme.ApprovedCap {
			return invalid("requested_cap", fmt.Sprintf("Ask for more than the approved cap of %d.", *programme.ApprovedCap))
		}
		waiting, err := model.Query[models.CapRequest]().WhereEq("programme_id", programme.ID).
			WhereEq("status", models.CapRequestPending).Exists(ctx)
		if err != nil {
			return err
		}
		if waiting {
			return auth.Deny("This programme already has a request waiting for its Dean.")
		}

		request = models.CapRequest{
			ProgrammeID: programme.ID, AdmissionIntakeID: &intake.ID, CurrentCap: programme.ApprovedCap,
			RequestedCap: requested, Reason: reason, Status: models.CapRequestPending, RequestedByID: models.CurrentUser(r).ID,
		}
		if err := model.Create(ctx, &request); err != nil {
			return err
		}

		was := "no cap"
		if programme.ApprovedCap != nil {
			was = fmt.Sprintf("%d", *programme.ApprovedCap)
		}
		tx := r.WithContext(ctx)
		link := CapLink
		approval, err := approvals.Submit(tx, approvals.Submission{
			SubjectType: models.CapRequestSubject,
			SubjectID:   request.ID,
			Title:       fmt.Sprintf("Raise the cap · %s, %s → %d places for %s", programme.Code, was, requested, intake.Name),
			Link:        &link,
			Chain:       Chain(programme.Department.FacultyID),
		}, reason)
		if err != nil {
			return err
		}
		if err := model.Update(ctx, &request, db.Values{"approval_request_id": approval.ID}); err != nil {
			return err
		}

		return audit.Record(tx, audit.Entry{
			Action: "programme.cap_requested", Subject: &audit.Subject{Type: "programme", ID: programme.ID}, After: request,
		})
	})

	return request, err
}

// SyncCap follows a cap request's approval. Once the Dean approves, the
// programme takes the higher cap; a cap never drops this way, so a request
// overtaken by a bigger one changes nothing.
func SyncCap(ctx context.Context, e events.ApprovalChanged) error {
	status := map[models.ApprovalStatus]models.CapRequestStatus{
		models.ApprovalReturned: models.CapRequestReturned,
		models.ApprovalApproved: models.CapRequestApproved,
	}[e.Status]
	if status == "" {
		return nil
	}
	request, err := model.Query[models.CapRequest]().WhereEq("id", e.SubjectID).
		WhereEq("approval_request_id", e.RequestID).WhereEq("status", models.CapRequestPending).LockForUpdate().First(ctx)
	if db.IsNotFound(err) {
		return nil
	} else if err != nil {
		return err
	}
	decision, err := model.Query[models.ApprovalAction]().With("actor").
		WhereEq("approval_request_id", e.RequestID).OrderByDesc("id").First(ctx)
	if err != nil {
		return err
	}
	if err := model.Update(ctx, &request, db.Values{"status": status, "decided_at": date.Now(ctx)}); err != nil {
		return err
	}
	if status == models.CapRequestReturned {
		return audit.System(ctx, audit.Entry{
			Actor: decision.Actor, Action: "programme.cap_returned", Subject: &audit.Subject{Type: "programme", ID: request.ProgrammeID},
			After: map[string]any{"cap_request_id": request.ID, "reason": decision.Comment},
		})
	}

	programme, err := model.Query[models.Programme]().WhereEq("id", request.ProgrammeID).LockForUpdate().Sole(ctx)
	if err != nil {
		return err
	}
	if programme.ApprovedCap != nil && *programme.ApprovedCap >= request.RequestedCap {
		return nil
	}
	before := programme.ApprovedCap
	if err := model.Update(ctx, &programme, db.Values{"approved_cap": request.RequestedCap}); err != nil {
		return err
	}

	return audit.System(ctx, audit.Entry{
		Actor: decision.Actor, Action: "programme.cap_raised", Subject: &audit.Subject{Type: "programme", ID: programme.ID},
		Before: map[string]any{"approved_cap": before}, After: map[string]any{"approved_cap": programme.ApprovedCap, "cap_request_id": request.ID},
	})
}

// CapAsk is where a programme's last request for a higher cap stands, shown
// beside its places while an intake is set up.
type CapAsk struct {
	ProgrammeID  int64                   `json:"programme_id"`
	RequestedCap int32                   `json:"requested_cap"`
	Status       models.CapRequestStatus `json:"status"`
	Comment      *string                 `json:"comment"`
}

// CapAsks are the programmes' latest requests that are still waiting or were
// sent back, keyed by programme.
func CapAsks(ctx context.Context) (map[int64]CapAsk, error) {
	rows, err := db.Select[CapAsk](ctx, `select distinct on (c.programme_id) c.programme_id, c.requested_cap, c.status,
			(select comment from approval_actions a where a.approval_request_id = c.approval_request_id order by a.id desc limit 1) as comment
		from programme_cap_requests c
		order by c.programme_id, c.id desc`)
	if err != nil {
		return nil, err
	}
	asks := map[int64]CapAsk{}
	for _, row := range rows {
		if row.Status != models.CapRequestApproved {
			asks[row.ProgrammeID] = row
		}
	}

	return asks, nil
}
