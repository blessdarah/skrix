// Package admissionrequests is admissions' inbox of applicant requests and
// each request's conversation.
package admissionrequests

import (
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/admissions"
	"app/models"
)

type Filter struct {
	Tab    string `json:"tab"`
	Search string `json:"q"`
}

// Row is one request in the inbox.
type Row struct {
	ID             int64             `json:"id"`
	Number         *string           `json:"number"`
	Kind           models.HelpKind   `json:"kind"`
	Subject        string            `json:"subject"`
	Field          *string           `json:"field"`
	CurrentValue   *string           `json:"current_value"`
	RequestedValue *string           `json:"requested_value"`
	Status         models.HelpStatus `json:"status"`
	ReplyBy        date.Date         `json:"reply_by"`
	InfoDueOn      *date.Date        `json:"info_due_on"`
	ResolvedAt     *time.Time        `json:"resolved_at"`
	Applicant      string            `json:"applicant"`
	Application    *string           `json:"application"`
	AssignedTo     *string           `json:"assigned_to"`
	Mine           bool              `json:"mine"`
}

var tabs = map[string][]any{
	"open":       {models.HelpNew, models.HelpInReview, models.HelpReplied, models.HelpAwaiting},
	"needs_info": {models.HelpNeedsInfo},
	"resolved":   {models.HelpResolved},
}

const perPage = 25

// Index lists the requests the active role reaches, the ones due soonest
// first.
func Index(r *web.Request) *web.Response {
	if err := admissions.MayView(r); err != nil {
		return web.Fail(err)
	}
	filter, err := r.Query[Filter]()
	if err != nil {
		return web.Fail(err)
	}
	if _, ok := tabs[filter.Tab]; !ok && filter.Tab != "all" {
		filter.Tab = "open"
	}
	visible, err := admissions.VisibleRequests(r)
	if err != nil {
		return web.Fail(err)
	}
	counts := map[string]int{}
	for tab, statuses := range tabs {
		if counts[tab], err = model.Query[models.HelpRequest]().Scope(visible).WhereIn("status", statuses).Count(r); err != nil {
			return web.Fail(err)
		}
	}
	counts["all"] = counts["open"] + counts["needs_info"] + counts["resolved"]
	today := date.Today(r)
	open := func() *model.Builder[models.HelpRequest] {
		return model.Query[models.HelpRequest]().Scope(visible).WhereIn("status", tabs["open"])
	}
	overdue, err := open().WhereRaw("reply_by < ?", today).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	dueTomorrow, err := open().WhereRaw("reply_by = ?", today.AddDays(1)).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	unassigned, err := open().WhereNull("assigned_to_id").Count(r)
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.HelpRequest]().Scope(visible).With("user", "application", "assigned_to")
	if statuses, ok := tabs[filter.Tab]; ok {
		query = query.WhereIn("status", statuses)
	}
	if search := strings.TrimSpace(filter.Search); search != "" {
		like := "%" + search + "%"
		query = query.WhereRaw(`(number ilike ? or user_id in (select id from users where name ilike ?)
			or application_id in (select id from applications where number ilike ?))`, like, like, like)
	}
	if filter.Tab == "resolved" {
		query = query.OrderByDesc("resolved_at")
	} else {
		query = query.OrderByRaw("status = 'resolved'").OrderBy("reply_by")
	}
	page, err := query.OrderBy("id").Paginate(r, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	me := models.CurrentUser(r).ID

	return inertia.Render("Students/Requests", inertia.Props{
		"filter": filter, "counts": counts, "today": today,
		"due": map[string]int{"overdue": overdue, "tomorrow": dueTomorrow, "unassigned": unassigned},
		"rows": page.Map(func(h models.HelpRequest) Row {
			row := Row{
				ID: h.ID, Number: h.Number, Kind: h.Kind, Subject: h.Subject, Field: h.Field, CurrentValue: h.CurrentValue,
				RequestedValue: h.RequestedValue, Status: h.Status, ReplyBy: h.ReplyBy, InfoDueOn: h.InfoDueOn,
				ResolvedAt: h.ResolvedAt, Mine: h.AssignedToID != nil && *h.AssignedToID == me,
			}
			if h.User != nil {
				row.Applicant = h.User.Name
			}
			if h.Application != nil {
				row.Application = h.Application.Number
			}
			if h.AssignedTo != nil {
				row.AssignedTo = &h.AssignedTo.Name
			}

			return row
		}),
	})
}

// Show is one request's conversation, with the applicant beside it. Only
// admissions staff read the staff-only notes.
func Show(r *web.Request) *web.Response {
	request, err := Find(r)
	if err != nil {
		return web.Fail(err)
	}
	canManage := admissions.MayManage(r) == nil
	thread, hidden, err := admissions.Thread(r, request, canManage)
	if err != nil {
		return web.Fail(err)
	}
	application := request.Application
	applicant := map[string]any{"name": "", "phone": nil, "number": application.Number, "application_id": application.ID, "status": application.Status}
	if request.User != nil {
		applicant["name"], applicant["phone"] = request.User.Name, request.User.Phone
	}
	if application.DecisionProgramme != nil && application.Status == models.ApplicationAdmitted {
		applicant["programme"] = application.DecisionProgramme
	}
	if offer, err := model.Query[models.Offer]().WhereEq("application_id", application.ID).First(r); err == nil {
		applicant["offer"] = offer.Status
	} else if !db.IsNotFound(err) {
		return web.Fail(err)
	}

	correction, err := admissions.ReviewCorrection(r, request)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Students/Request", inertia.Props{
		"request": request, "thread": thread, "hiddenNotes": hidden, "applicant": applicant,
		"canManage": canManage, "today": date.Today(r), "correction": correction,
	})
}

// Find is the request in the path, if the active role reaches it.
func Find(r *web.Request) (models.HelpRequest, error) {
	if err := admissions.MayView(r); err != nil {
		return models.HelpRequest{}, err
	}
	id, err := strconv.ParseInt(r.PathValue("request"), 10, 64)
	if err != nil {
		return models.HelpRequest{}, auth.DenyAsNotFound()
	}
	visible, err := admissions.VisibleRequests(r)
	if err != nil {
		return models.HelpRequest{}, err
	}
	request, err := model.Query[models.HelpRequest]().Scope(visible).
		With("user", "application.decision_programme", "assigned_to").WhereEq("id", id).First(r)
	if db.IsNotFound(err) {
		return request, auth.DenyAsNotFound()
	}

	return request, err
}
