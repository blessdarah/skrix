// Package admissionapplications lists an intake's applications and shows
// each one's record to admissions staff.
package admissionapplications

import (
	"encoding/json"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/admissions"
	"app/models"
	"app/uploads"
)

type Filter struct {
	Intake int64  `json:"intake"`
	Status string `json:"status"`
}

type Row struct {
	models.Application
	Verified int `json:"verified"`
	Unclear  int `json:"unclear"`
}

// Index lists one intake's applications, newest activity first, defaulting
// to the latest intake.
func Index(r *web.Request) *web.Response {
	if err := admissions.MayView(r); err != nil {
		return web.Fail(err)
	}
	filter, err := r.Query[Filter]()
	if err != nil {
		return web.Fail(err)
	}
	visibleIntakes, err := admissions.VisibleIntakes(r)
	if err != nil {
		return web.Fail(err)
	}
	visible, err := admissions.VisibleApplications(r)
	if err != nil {
		return web.Fail(err)
	}
	intakes, err := model.Query[models.AdmissionIntake]().With("academic_year").Scope(visibleIntakes).
		WhereNe("status", models.IntakeDraft).OrderByDesc("created_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(intakes) == 0 {
		return inertia.Render("Students/Applications", inertia.Props{"intakes": intakes, "intake": nil, "applications": []Row{}, "counts": map[string]int{}})
	}
	intake := intakes[0]
	if i := slices.IndexFunc(intakes, func(in models.AdmissionIntake) bool { return in.ID == filter.Intake }); i >= 0 {
		intake = intakes[i]
	}

	applications, err := model.Query[models.Application]().With("user", "choices.programme", "documents", "fee_payment").
		Scope(visible).WhereEq("admission_intake_id", intake.ID).OrderByDesc("updated_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	counts := map[string]int{"all": len(applications)}
	rows := make([]Row, 0, len(applications))
	for _, application := range applications {
		counts[string(application.Status)]++
		if filter.Status != "" && string(application.Status) != filter.Status {
			continue
		}
		row := Row{Application: application}
		for _, d := range application.Documents {
			switch d.Status {
			case models.DocumentVerified:
				row.Verified++
			case models.DocumentRejected:
				row.Unclear++
			}
		}
		rows = append(rows, row)
	}

	return inertia.Render("Students/Applications", inertia.Props{
		"intakes": intakes, "intake": intake, "applications": rows, "counts": counts, "status": filter.Status,
	})
}

type Document struct {
	models.ApplicationDocument
	URL         string `json:"url"`
	PreviousURL string `json:"previous_url"`
}

type Event struct {
	ID     int64     `json:"id"`
	Action string    `json:"action"`
	At     time.Time `json:"at"`
	Actor  string    `json:"actor"`
	Role   *string   `json:"role"`
	Self   bool      `json:"self"`
	// Document is the key of the document an event is about, if any.
	Document string `json:"document"`
}

// Show is one application's record: overview, documents, payments and
// history.
func Show(r *web.Request) *web.Response {
	if err := admissions.MayView(r); err != nil {
		return web.Fail(err)
	}
	application, err := admissions.Find(r)
	if err != nil {
		return web.Fail(err)
	}

	documents := make([]Document, 0, len(application.Documents))
	for _, d := range application.Documents {
		document := Document{ApplicationDocument: d}
		if d.StoredFile != nil {
			if document.URL, err = uploads.SignedURL(r, *d.StoredFile); err != nil {
				return web.Fail(err)
			}
		}
		if d.PreviousStoredFile != nil {
			if document.PreviousURL, err = uploads.SignedURL(r, *d.PreviousStoredFile); err != nil {
				return web.Fail(err)
			}
		}
		documents = append(documents, document)
	}
	application.Documents = nil

	history, err := history(r, application)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Students/Application", inertia.Props{
		"application": application,
		"documents":   documents,
		"history":     history,
		"canManage":   admissions.MayManage(r) == nil,
		"reviewable":  slices.Contains(admissions.Reviewable, application.Status),
		"today":       date.Today(r),
	})
}

func history(r *web.Request, application models.Application) ([]Event, error) {
	events, err := model.Query[models.AuditEvent]().WhereEq("subject_type", admissions.ApplicationSubject).
		WhereEq("subject_id", application.ID).OrderByDesc("at").OrderByDesc("id").Get(r)
	if err != nil {
		return nil, err
	}
	var ids []any
	for _, e := range events {
		if e.ActorID != nil {
			ids = append(ids, *e.ActorID)
		}
	}
	names := map[int64]string{}
	if len(ids) > 0 {
		actors, err := model.Query[models.User]().WhereIn("id", ids).Get(r)
		if err != nil {
			return nil, err
		}
		for _, a := range actors {
			names[a.ID] = a.Name
		}
	}

	rows := make([]Event, 0, len(events))
	for _, e := range events {
		row := Event{ID: e.ID, Action: e.Action, At: e.At, Role: e.RoleKey}
		for _, change := range []*db.JSON[json.RawMessage]{e.After, e.Before} {
			var document struct {
				Key string `json:"key"`
			}
			if row.Document == "" && change != nil && json.Unmarshal(change.V, &document) == nil {
				row.Document = document.Key
			}
		}
		if e.ActorID != nil {
			row.Actor = names[*e.ActorID]
			row.Self = *e.ActorID == application.UserID
		}
		rows = append(rows, row)
	}

	return rows, nil
}
