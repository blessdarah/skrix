package admissions

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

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
	"app/uploads"
)

// ListSubject is how audit events name an admission list.
const ListSubject = "admission_list"

// Readiness is how far a faculty's decisions in an intake have got, and the
// list it sent to its Dean, if any.
type Readiness struct {
	FacultyID   int64                       `json:"faculty_id" db:"faculty_id"`
	Name        string                      `json:"name" db:"name"`
	Code        string                      `json:"code" db:"code"`
	ToReview    int                         `json:"to_review" db:"to_review"`
	Shortlisted int                         `json:"shortlisted" db:"shortlisted"`
	Waitlisted  int                         `json:"waitlisted" db:"waitlisted"`
	NotAdmitted int                         `json:"not_admitted" db:"not_admitted"`
	ListID      *int64                      `json:"list_id" db:"list_id"`
	ListStatus  *models.AdmissionListStatus `json:"list_status" db:"list_status"`
}

// Decided counts the applications that have a decision.
func (r Readiness) Decided() int {
	return r.Shortlisted + r.Waitlisted + r.NotAdmitted
}

// placed puts each application under review in a faculty: the one of the
// programme decided on, or of its first choice while undecided.
const placed = `
	select a.id, a.decision, d.faculty_id
	from applications a
	join programmes p on p.id = coalesce(a.decision_programme_id,
		(select c.programme_id from application_choices c where c.application_id = a.id order by c.rank limit 1))
	join departments d on d.id = p.department_id
	where a.admission_intake_id = ? and a.status in (?, ?, ?)`

// ReadinessOf is every faculty taking part in an intake, with its decisions
// so far and its admission list.
func ReadinessOf(ctx context.Context, intakeID int64) ([]Readiness, error) {
	return db.Select[Readiness](ctx, `
		with placed as (`+placed+`)
		select f.id as faculty_id, f.name, f.code,
			count(pl.id) filter (where pl.decision is null) as to_review,
			count(pl.id) filter (where pl.decision = ?) as shortlisted,
			count(pl.id) filter (where pl.decision = ?) as waitlisted,
			count(pl.id) filter (where pl.decision = ?) as not_admitted,
			l.id as list_id, l.status as list_status
		from faculties f
		left join placed pl on pl.faculty_id = f.id
		left join admission_lists l on l.admission_intake_id = ? and l.faculty_id = f.id
		where f.id in (
			select d.faculty_id from admission_intake_programmes ip
			join programmes p on p.id = ip.programme_id
			join departments d on d.id = p.department_id
			where ip.admission_intake_id = ?)
		group by f.id, f.name, f.code, l.id, l.status
		order by f.name`,
		intakeID, models.ApplicationSubmitted, models.ApplicationInVetting, models.ApplicationNeedsInfo,
		models.DecisionShortlisted, models.DecisionWaitlisted, models.DecisionNotAdmitted, intakeID, intakeID)
}

// Chain is who approves a faculty's admission list: its Dean.
func Chain(facultyID int64) []models.ApprovalStep {
	return []models.ApprovalStep{{Label: "Dean", RoleKey: "dean", ScopeType: models.ScopeFaculty, ScopeID: &facultyID}}
}

// ListLink is the admission list's page.
func ListLink(list models.AdmissionList) string {
	return "/staff/students/admission-lists/" + strconv.FormatInt(list.ID, 10)
}

// SendList sends a faculty's decisions in a closed intake to its Dean, or
// sends a returned list again. Every application under review in the faculty
// needs a decision first, and from then on those decisions can't change
// until the Dean returns the list.
func SendList(r *web.Request, intakeID, facultyID int64, comment *string) (models.AdmissionList, error) {
	var list models.AdmissionList
	if ours, err := ReachesFaculty(r, facultyID); err != nil {
		return list, err
	} else if !ours {
		return list, auth.DenyAsNotFound()
	}
	err := db.Transaction(r, func(ctx context.Context) error {
		tx := r.WithContext(ctx)
		if err := lockDecisions(ctx, intakeID); err != nil {
			return err
		}
		intake, err := model.Query[models.AdmissionIntake]().With("academic_year").WhereEq("id", intakeID).First(ctx)
		if db.IsNotFound(err) {
			return auth.DenyAsNotFound()
		} else if err != nil {
			return err
		}
		if intake.Status != models.IntakeClosed {
			return invalid("faculty_id", "Applications are still open. Send the list once the intake closes, so no decision changes under the Dean.")
		}
		readiness, err := ReadinessOf(ctx, intake.ID)
		if err != nil {
			return err
		}
		var faculty *Readiness
		for i := range readiness {
			if readiness[i].FacultyID == facultyID {
				faculty = &readiness[i]
			}
		}
		switch {
		case faculty == nil:
			return invalid("faculty_id", "That faculty has no programmes in this intake.")
		case faculty.ListStatus != nil && *faculty.ListStatus == models.AdmissionListPending:
			return invalid("faculty_id", "The "+faculty.Name+" list is already with the Dean.")
		case faculty.ListStatus != nil && *faculty.ListStatus == models.AdmissionListApproved:
			return invalid("faculty_id", "The Dean already approved the "+faculty.Name+" list.")
		case faculty.ToReview > 0:
			return invalid("faculty_id", fmt.Sprintf("%d applications in the %s still need a decision.", faculty.ToReview, faculty.Name))
		case faculty.Decided() == 0:
			return invalid("faculty_id", "Nothing in the "+faculty.Name+" has been decided yet.")
		}

		now := date.Now(ctx)
		user := models.CurrentUser(r)
		before := models.AdmissionList{}
		if faculty.ListID != nil {
			if list, err = model.Query[models.AdmissionList]().WhereEq("id", *faculty.ListID).LockForUpdate().Sole(ctx); err != nil {
				return err
			}
			before = list
			if err := model.Update(ctx, &list, db.Values{
				"version": list.Version + 1, "status": models.AdmissionListPending, "approval_request_id": nil,
				"sent_by_id": user.ID, "sent_at": now,
			}); err != nil {
				return err
			}
		} else {
			list = models.AdmissionList{
				AdmissionIntakeID: intake.ID, FacultyID: facultyID, Code: listCode(intake, faculty.Code), Version: 1,
				Status: models.AdmissionListPending, SentByID: user.ID, SentAt: now,
			}
			if err := model.Create(ctx, &list); err != nil {
				return err
			}
		}
		if _, err := db.Exec(ctx, "update applications set admission_list_id = null where admission_list_id = ?", list.ID); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `update applications set admission_list_id = ? where id in (
				select id from (`+placed+`) pl where pl.faculty_id = ? and pl.decision is not null)`,
			list.ID, intake.ID, models.ApplicationSubmitted, models.ApplicationInVetting, models.ApplicationNeedsInfo, facultyID); err != nil {
			return err
		}

		link := ListLink(list)
		if _, err := approvals.Submit(tx, approvals.Submission{
			SubjectType: models.AdmissionListSubject,
			SubjectID:   list.ID,
			Title:       fmt.Sprintf("Admission list · %s, %s, %d applicants", faculty.Name, intake.Name, faculty.Decided()),
			Link:        &link,
			Chain:       Chain(facultyID),
		}, comment); err != nil {
			return err
		}
		if list, err = model.Find[models.AdmissionList](ctx, list.ID); err != nil {
			return err
		}

		return audit.Record(tx, audit.Entry{Action: "admission_list.sent", Subject: &audit.Subject{Type: ListSubject, ID: list.ID}, Before: before, After: list})
	})

	return list, err
}

// SyncList keeps an admission list in step with its approval request. When
// the Dean approves it, every application on it takes its decision as its
// outcome, which the applicant then sees, admitted applicants get their
// offer, and the document copies kept for comparison go.
func SyncList(ctx context.Context, e events.ApprovalChanged) error {
	status := map[models.ApprovalStatus]models.AdmissionListStatus{
		models.ApprovalPending:  models.AdmissionListPending,
		models.ApprovalReturned: models.AdmissionListReturned,
		models.ApprovalApproved: models.AdmissionListApproved,
	}[e.Status]
	if status == "" {
		return nil
	}
	values := db.Values{"status": status, "approval_request_id": e.RequestID}
	if status == models.AdmissionListApproved {
		values["approved_at"] = date.Now(ctx)
	}

	// Only the list's own request moves it, and an approved list never
	// changes, so a stale request can't reopen it.
	moved, err := model.Query[models.AdmissionList]().
		WhereEq("id", e.SubjectID).
		WhereNe("status", models.AdmissionListApproved).
		WhereGroup(func(q *model.Builder[models.AdmissionList]) *model.Builder[models.AdmissionList] {
			return q.WhereNull("approval_request_id").OrWhereEq("approval_request_id", e.RequestID)
		}).
		Update(ctx, values)
	if err != nil || moved == 0 || status != models.AdmissionListApproved {
		return err
	}

	return publish(ctx, e.SubjectID)
}

// outcomes is the status each decision publishes as.
var outcomes = map[models.Decision]models.ApplicationStatus{
	models.DecisionShortlisted: models.ApplicationAdmitted,
	models.DecisionWaitlisted:  models.ApplicationWaitlisted,
	models.DecisionNotAdmitted: models.ApplicationNotAdmitted,
}

func publish(ctx context.Context, listID int64) error {
	statuses := make([]any, len(Reviewable))
	for i, s := range Reviewable {
		statuses[i] = s
	}
	applications, err := model.Query[models.Application]().WhereEq("admission_list_id", listID).
		WhereIn("status", statuses).WhereNotNull("decision").LockForUpdate().Get(ctx)
	if err != nil {
		return err
	}
	var earlier []int64
	var admitted []models.Application
	for _, application := range applications {
		if err := model.Update(ctx, &application, db.Values{"status": outcomes[*application.Decision]}); err != nil {
			return err
		}
		if outcomes[*application.Decision] == models.ApplicationAdmitted {
			application.Status = models.ApplicationAdmitted
			admitted = append(admitted, application)
		}
		released, err := releaseEarlierCopies(ctx, application.ID)
		if err != nil {
			return err
		}
		earlier = append(earlier, released...)
	}
	if len(admitted) > 0 {
		list, err := model.Query[models.AdmissionList]().With("intake").WhereEq("id", listID).Sole(ctx)
		if err != nil {
			return err
		}
		if err := makeOffers(ctx, *list.Intake, admitted); err != nil {
			return err
		}
	}
	if len(earlier) == 0 {
		return nil
	}

	return db.AfterCommit(ctx, func(ctx context.Context) error {
		for _, id := range earlier {
			uploads.Forget(ctx, id)
		}

		return nil
	})
}

// ReadinessIn is ReadinessOf for the faculties the active role covers, so a
// faculty's officer sends only its own list.
func ReadinessIn(r *web.Request, intakeID int64) ([]Readiness, error) {
	readiness, err := ReadinessOf(r, intakeID)
	if err != nil {
		return nil, err
	}
	ours := readiness[:0]
	for _, faculty := range readiness {
		if reached, err := ReachesFaculty(r, faculty.FacultyID); err != nil {
			return nil, err
		} else if reached {
			ours = append(ours, faculty)
		}
	}

	return ours, nil
}

// FindList loads the route's admission list for someone who may see it:
// admissions staff, and the faculty's Dean and its departments. Anyone else
// is told it doesn't exist.
func FindList(r *web.Request) (models.AdmissionList, error) {
	if err := MayView(r); err != nil {
		return models.AdmissionList{}, err
	}
	id, err := strconv.ParseInt(r.PathValue("list"), 10, 64)
	if err != nil {
		return models.AdmissionList{}, &web.Error{Status: http.StatusNotFound}
	}
	list, err := model.Query[models.AdmissionList]().With("intake.academic_year", "faculty", "sent_by").WhereEq("id", id).First(r)
	if db.IsNotFound(err) {
		return list, auth.DenyAsNotFound()
	} else if err != nil {
		return list, err
	}
	active, err := access.Active(r)
	if err != nil {
		return list, err
	}
	switch {
	case active == nil:
		return list, auth.DenyAsNotFound()
	case active.ScopeType == models.ScopeUniversity:
		return list, nil
	case active.ScopeType == models.ScopeFaculty && active.ScopeID != nil && *active.ScopeID == list.FacultyID:
		return list, nil
	case active.ScopeType == models.ScopeDepartment && active.ScopeID != nil:
		inFaculty, err := model.Query[models.Department]().WhereEq("id", *active.ScopeID).WhereEq("faculty_id", list.FacultyID).Exists(r)
		if err != nil || inFaculty {
			return list, err
		}
	}

	return list, auth.DenyAsNotFound()
}

// frozen is the first admission list that holds any of the applications or
// covers the faculty of any of the programmes, while its Dean holds it or
// after approving it.
func frozen(ctx context.Context, intakeID int64, applications []models.Application, programmes []int64) (*models.AdmissionList, error) {
	lists := []int64{0}
	for _, a := range applications {
		if a.AdmissionListID != nil {
			lists = append(lists, *a.AdmissionListID)
		}
	}
	query := model.Query[models.AdmissionList]().With("faculty").WhereEq("admission_intake_id", intakeID).
		WhereIn("status", []any{models.AdmissionListPending, models.AdmissionListApproved}).
		WhereGroup(func(q *model.Builder[models.AdmissionList]) *model.Builder[models.AdmissionList] {
			q = q.WhereRaw("id in (" + idList(lists) + ")")
			if len(programmes) > 0 {
				q = q.OrWhereRaw("faculty_id in (select d.faculty_id from programmes p join departments d on d.id = p.department_id where p.id in (" + idList(programmes) + "))")
			}
			return q
		})
	list, err := query.First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}

	return &list, err
}

// frozenReason says why a frozen list's decisions can't change.
func frozenReason(list models.AdmissionList) string {
	name := "faculty's"
	if list.Faculty != nil {
		name = list.Faculty.Name
	}
	if list.Status == models.AdmissionListApproved {
		return "The Dean approved the " + name + " admission list, so its decisions can't change here."
	}

	return "The " + name + " admission list is with the Dean, so its decisions can't change until it comes back."
}

func lockDecisions(ctx context.Context, intakeID int64) error {
	_, err := db.Exec(ctx, "select pg_advisory_xact_lock(hashtext(?))", "admissions:decisions:"+strconv.FormatInt(intakeID, 10))

	return err
}

// listCode names a list from its faculty and the intake's year: the Faculty
// of Science's list for INT-2627-MAIN is ADM-FS-2627.
func listCode(intake models.AdmissionIntake, faculty string) string {
	year := ""
	if parts := strings.Split(intake.Code, "-"); len(parts) > 1 {
		year = "-" + parts[1]
	}

	return "ADM-" + strings.ToUpper(faculty) + year
}

func idList(ids []int64) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = strconv.FormatInt(id, 10)
	}

	return strings.Join(parts, ",")
}

// ListRequest is the approval request the list is with, for its Dean to
// decide.
func ListRequest(ctx context.Context, list models.AdmissionList) (models.ApprovalRequest, error) {
	if list.ApprovalRequestID == nil {
		return models.ApprovalRequest{}, auth.Deny("This list isn't waiting for the Dean.")
	}

	return model.Find[models.ApprovalRequest](ctx, *list.ApprovalRequestID)
}
