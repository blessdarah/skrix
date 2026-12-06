package admissions

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
)

// Verdict is one decision taken on a set of an intake's applications.
type Verdict struct {
	IntakeID     int64
	Applications []int64
	Decision     models.Decision
	// ProgrammeID is the programme decided on; each application's first
	// choice when nil.
	ProgrammeID *int64
	Note        string
}

// Places is a programme's capacity in an intake and how much of it the
// shortlist already takes.
type Places struct {
	ProgrammeID int64 `json:"programme_id" db:"programme_id"`
	Places      int   `json:"places" db:"places"`
	Shortlisted int   `json:"shortlisted" db:"shortlisted"`
}

// Decide shortlists, waitlists or turns down applications. Only one whose
// documents are all verified can be shortlisted or waitlisted; any under
// review can be turned down, with a reason. A programme's shortlist never
// grows past its places. Applicants see nothing until the Dean approves the
// admission list.
func Decide(r *web.Request, verdict Verdict) error {
	if !slices.Contains([]models.Decision{models.DecisionShortlisted, models.DecisionWaitlisted, models.DecisionNotAdmitted}, verdict.Decision) {
		return invalid("decision", "Choose shortlist, waitlist or not admitted.")
	}
	note := strings.TrimSpace(verdict.Note)
	if verdict.Decision == models.DecisionNotAdmitted && note == "" {
		return invalid("note", "Give a reason. The applicant will see it in their letter.")
	}
	if len(verdict.Applications) == 0 {
		return invalid("applications", "Choose at least one application.")
	}
	visible, err := VisibleApplications(r)
	if err != nil {
		return err
	}

	return db.Transaction(r, func(ctx context.Context) error {
		if err := lockDecisions(ctx, verdict.IntakeID); err != nil {
			return err
		}
		ids := make([]any, len(verdict.Applications))
		for i, id := range verdict.Applications {
			ids[i] = id
		}
		applications, err := model.Query[models.Application]().Scope(visible).With("user", "choices.programme").
			WhereEq("admission_intake_id", verdict.IntakeID).WhereIn("id", ids).OrderBy("id").LockForUpdate().Get(ctx)
		if err != nil {
			return err
		}
		if len(applications) != len(verdict.Applications) {
			return auth.DenyAsNotFound()
		}

		adding := map[int64]int{}
		programmes := map[int64]string{}
		decided := make([]int64, len(applications))
		for i, application := range applications {
			programme, err := decidable(application, verdict)
			if err != nil {
				return err
			}
			decided[i] = programme.ID
			programmes[programme.ID] = programme.Name
			if verdict.Decision == models.DecisionShortlisted {
				adding[programme.ID]++
			}
		}
		if ours, err := reachesProgrammes(r.WithContext(ctx), decided); err != nil {
			return err
		} else if !ours {
			return invalid("programme_id", "That programme belongs to another faculty. Its own admissions officers decide on it.")
		}
		if list, err := frozen(ctx, verdict.IntakeID, applications, decided); err != nil {
			return err
		} else if list != nil {
			return invalid("applications", frozenReason(*list))
		}
		if err := roomFor(ctx, verdict, adding, programmes); err != nil {
			return err
		}

		now := date.Now(ctx)
		by := models.CurrentUser(r).ID
		for i, application := range applications {
			values := db.Values{
				"decision": verdict.Decision, "decision_programme_id": decided[i], "decision_note": nil,
				"decided_by_id": by, "decided_at": now,
			}
			if note != "" {
				values["decision_note"] = note
			}
			if err := model.Update(ctx, &application, values); err != nil {
				return err
			}
			if err := audit.Record(r.WithContext(ctx), audit.Entry{
				Action:  "application.decided",
				Subject: &audit.Subject{Type: ApplicationSubject, ID: application.ID},
				After:   map[string]any{"decision": verdict.Decision, "programme_id": decided[i], "note": values["decision_note"]},
			}); err != nil {
				return err
			}
		}

		return nil
	})
}

// decidable is the programme an application is decided on, or why it can't
// take the decision.
func decidable(application models.Application, verdict Verdict) (models.Programme, error) {
	name := applicantName(application)
	if !slices.Contains(Reviewable, application.Status) {
		return models.Programme{}, invalid("applications", name+"'s application is no longer under review.")
	}
	if verdict.Decision != models.DecisionNotAdmitted && application.Status != models.ApplicationInVetting {
		return models.Programme{}, invalid("applications", name+"'s documents aren't all verified yet. Verify them before shortlisting or waitlisting; you can still mark the application not admitted.")
	}
	for _, choice := range application.Choices {
		if choice.Programme == nil {
			continue
		}
		if verdict.ProgrammeID == nil && choice.Rank == 1 || verdict.ProgrammeID != nil && choice.ProgrammeID == *verdict.ProgrammeID {
			return *choice.Programme, nil
		}
	}

	return models.Programme{}, invalid("programme_id", name+" didn't choose that programme.")
}

// roomFor refuses a shortlist that would take a programme past its places.
func roomFor(ctx context.Context, verdict Verdict, adding map[int64]int, names map[int64]string) error {
	if len(adding) == 0 {
		return nil
	}
	places, err := PlacesIn(ctx, verdict.IntakeID, verdict.Applications)
	if err != nil {
		return err
	}
	for programmeID, count := range adding {
		i := slices.IndexFunc(places, func(p Places) bool { return p.ProgrammeID == programmeID })
		if i < 0 {
			return invalid("programme_id", names[programmeID]+" isn't offered in this intake.")
		}
		if left := places[i].Places - places[i].Shortlisted; count > left {
			return invalid("applications", fmt.Sprintf("%s has %d places left; you chose %d applications.", names[programmeID], max(left, 0), count))
		}
	}

	return nil
}

// PlacesIn is each programme's places in an intake and its shortlist so far,
// leaving out the applications given, which are being decided again.
func PlacesIn(ctx context.Context, intakeID int64, except []int64) ([]Places, error) {
	excluded := "0"
	if len(except) > 0 {
		parts := make([]string, len(except))
		for i, id := range except {
			parts[i] = strconv.FormatInt(id, 10)
		}
		excluded = strings.Join(parts, ",")
	}

	return db.Select[Places](ctx, `
		select ip.programme_id, ip.places, count(a.id) as shortlisted
		from admission_intake_programmes ip
		left join applications a on a.admission_intake_id = ip.admission_intake_id
			and a.decision_programme_id = ip.programme_id and a.decision = ?
			and a.status in (?, ?, ?) and a.id not in (`+excluded+`)
		where ip.admission_intake_id = ?
		group by ip.programme_id, ip.places
		order by ip.programme_id`,
		models.DecisionShortlisted, models.ApplicationSubmitted, models.ApplicationInVetting, models.ApplicationNeedsInfo, intakeID)
}

// ToReview counts the applications the user may see that still wait for a
// decision.
func ToReview(r *web.Request) (int, error) {
	visible, err := VisibleApplications(r)
	if err != nil {
		return 0, err
	}
	statuses := make([]any, len(Reviewable))
	for i, s := range Reviewable {
		statuses[i] = s
	}

	return model.Query[models.Application]().Scope(visible).WhereIn("status", statuses).WhereNull("decision").Count(r)
}

// Reconsider puts an application back in the queue without a decision.
func Reconsider(r *web.Request, application models.Application) error {
	if application.Decision == nil {
		return auth.Deny("This application hasn't been decided.")
	}
	if !slices.Contains(Reviewable, application.Status) {
		return auth.Deny("This application is no longer under review.")
	}

	return db.Transaction(r, func(ctx context.Context) error {
		if err := lockDecisions(ctx, application.AdmissionIntakeID); err != nil {
			return err
		}
		if list, err := frozen(ctx, application.AdmissionIntakeID, []models.Application{application}, nil); err != nil {
			return err
		} else if list != nil {
			return auth.Deny(frozenReason(*list))
		}
		if err := model.Update(ctx, &application, undecided()); err != nil {
			return err
		}

		return audit.Record(r.WithContext(ctx), audit.Entry{
			Action:  "application.reconsidered",
			Subject: &audit.Subject{Type: ApplicationSubject, ID: application.ID},
			Before:  map[string]any{"decision": application.Decision},
		})
	})
}

func undecided() db.Values {
	return db.Values{"decision": nil, "decision_programme_id": nil, "decision_note": nil, "decided_by_id": nil, "decided_at": nil}
}

func invalid(field, message string) error {
	return &web.InputError{Fields: validation.Errors{{Field: field, Messages: []string{message}}}}
}

func applicantName(application models.Application) string {
	if application.User != nil {
		return application.User.Name
	}

	return "This applicant"
}
