// Package admissionlists is a faculty's admission list: admissions staff send
// its decisions to the Dean, who approves or returns them here.
package admissionlists

import (
	"slices"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/admissions"
	"app/approvals"
	"app/models"
)

type Form struct {
	Intake    int64   `json:"intake"`
	FacultyID int64   `json:"faculty_id"`
	Comment   *string `json:"comment"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Intake, rule.Required),
		rule.Field(&f.FacultyID, rule.Required),
		rule.Field(&f.Comment, rule.Max(2000)),
	)
}

// Store sends a faculty's decisions to its Dean.
func Store(r *web.Request) *web.Response {
	if err := admissions.MayManage(r); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	list, err := admissions.SendList(r, form.Intake, form.FacultyID, form.Comment)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "list.sent")

	return web.Redirect(admissions.ListLink(list))
}

type Filter struct {
	Tab string `json:"tab"`
}

// Tabs split the list: totals per programme, then each outcome.
var Tabs = []string{"programmes", "shortlisted", "waitlisted", "not_admitted"}

// Programme is one of the faculty's programmes in the intake, with what the
// list decides for it.
type Programme struct {
	ProgrammeID int64  `json:"programme_id" db:"programme_id"`
	Name        string `json:"name" db:"name"`
	Code        string `json:"code" db:"code"`
	Places      int    `json:"places" db:"places"`
	Shortlisted int    `json:"shortlisted" db:"shortlisted"`
	Waitlisted  int    `json:"waitlisted" db:"waitlisted"`
	NotAdmitted int    `json:"not_admitted" db:"not_admitted"`
}

// Row is one applicant on the list.
type Row struct {
	ID        int64                    `json:"id"`
	Number    *string                  `json:"number"`
	Applicant string                   `json:"applicant"`
	Status    models.ApplicationStatus `json:"status"`
	Programme string                   `json:"programme"`
	Code      string                   `json:"code"`
	Note      *string                  `json:"note"`
	DecidedBy string                   `json:"decided_by"`
}

// Step is one entry of the list's approval trail.
type Step struct {
	Action  string    `json:"action"`
	Actor   string    `json:"actor"`
	Comment *string   `json:"comment"`
	At      time.Time `json:"at"`
}

const perPage = 25

// Show is the list as the Dean reviews it: the totals per programme, who is
// on it, and its approval trail.
func Show(r *web.Request) *web.Response {
	list, err := admissions.FindList(r)
	if err != nil {
		return web.Fail(err)
	}
	filter, err := r.Query[Filter]()
	if err != nil {
		return web.Fail(err)
	}
	if !slices.Contains(Tabs, filter.Tab) {
		filter.Tab = Tabs[0]
	}

	programmes, err := programmesOn(r, list)
	if err != nil {
		return web.Fail(err)
	}
	counts := map[string]int{"programmes": len(programmes)}
	for _, p := range programmes {
		counts["shortlisted"] += p.Shortlisted
		counts["waitlisted"] += p.Waitlisted
		counts["not_admitted"] += p.NotAdmitted
	}

	props := inertia.Props{
		"list": list, "filter": filter, "programmes": programmes, "counts": counts, "applications": nil,
		"canManage": admissions.MayManage(r) == nil, "canDecide": false, "trail": []Step{},
	}
	if filter.Tab != "programmes" {
		page, err := model.Query[models.Application]().With("user", "decision_programme", "decided_by").
			WhereEq("admission_list_id", list.ID).WhereEq("decision", filter.Tab).
			OrderBy("decision_programme_id").OrderBy("id").Paginate(r, r.Page(perPage))
		if err != nil {
			return web.Fail(err)
		}
		props["applications"] = page.Map(row)
	}

	requests, err := model.Query[models.ApprovalRequest]().With("actions.actor").
		WhereEq("subject_type", models.AdmissionListSubject).WhereEq("subject_id", list.ID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	var trail []Step
	for _, request := range requests {
		for _, action := range request.Actions {
			step := Step{Action: action.Action, Comment: action.Comment, At: action.At}
			if action.Actor != nil {
				step.Actor = action.Actor.Name
			}
			trail = append(trail, step)
		}
		if list.ApprovalRequestID != nil && request.ID == *list.ApprovalRequestID {
			props["canDecide"] = approvals.Decides(r, request)
		}
	}
	slices.SortStableFunc(trail, func(a, b Step) int { return a.At.Compare(b.At) })
	if trail != nil {
		props["trail"] = trail
	}

	return inertia.Render("Students/AdmissionList", props)
}

func programmesOn(r *web.Request, list models.AdmissionList) ([]Programme, error) {
	return db.Select[Programme](r, `
		select p.id as programme_id, p.name, p.code, ip.places,
			count(a.id) filter (where a.decision = ?) as shortlisted,
			count(a.id) filter (where a.decision = ?) as waitlisted,
			count(a.id) filter (where a.decision = ?) as not_admitted
		from admission_intake_programmes ip
		join programmes p on p.id = ip.programme_id
		join departments d on d.id = p.department_id
		left join applications a on a.admission_list_id = ? and a.decision_programme_id = p.id
		where ip.admission_intake_id = ? and d.faculty_id = ?
		group by p.id, p.name, p.code, ip.places
		order by p.code`,
		models.DecisionShortlisted, models.DecisionWaitlisted, models.DecisionNotAdmitted, list.ID, list.AdmissionIntakeID, list.FacultyID)
}

func row(application models.Application) Row {
	row := Row{ID: application.ID, Number: application.Number, Status: application.Status, Note: application.DecisionNote}
	if application.User != nil {
		row.Applicant = application.User.Name
	}
	if application.DecisionProgramme != nil {
		row.Programme, row.Code = application.DecisionProgramme.Name, application.DecisionProgramme.Code
	}
	if application.DecidedBy != nil {
		row.DecidedBy = application.DecidedBy.Name
	}

	return row
}
