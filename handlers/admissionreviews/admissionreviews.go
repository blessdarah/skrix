// Package admissionreviews is the review queue: an intake's applications
// still under review, waiting for an admissions officer's decision.
package admissionreviews

import (
	"slices"
	"strings"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/admissions"
	"app/models"
)

type Filter struct {
	Intake    int64  `json:"intake"`
	Tab       string `json:"tab"`
	Programme int64  `json:"programme"`
}

// Row is one application in the queue.
type Row struct {
	ID          int64                    `json:"id"`
	Number      *string                  `json:"number"`
	Status      models.ApplicationStatus `json:"status"`
	Applicant   string                   `json:"applicant"`
	Exam        *Exam                    `json:"exam"`
	Documents   int                      `json:"documents"`
	Verified    int                      `json:"verified"`
	Unclear     int                      `json:"unclear"`
	Choices     []Choice                 `json:"choices"`
	Decision    *models.Decision         `json:"decision"`
	DecidedFor  *int64                   `json:"decided_for"`
	Note        *string                  `json:"note"`
	DecidedBy   string                   `json:"decided_by"`
	DecidedAt   *time.Time               `json:"decided_at"`
	SubmittedAt *time.Time               `json:"submitted_at"`
}

type Exam struct {
	Kind     models.ExamKind `json:"kind"`
	Series   string          `json:"series"`
	Subjects int             `json:"subjects"`
}

type Choice struct {
	Rank        int16  `json:"rank"`
	ProgrammeID int64  `json:"programme_id"`
	Name        string `json:"name"`
	Code        string `json:"code"`
}

type Programme struct {
	admissions.Places
	Name string `json:"name"`
	Code string `json:"code"`
}

// Tabs split the queue: still to decide, each decision, and everything under
// review.
var Tabs = []string{"to_review", "shortlisted", "waitlisted", "not_admitted", "all"}

const perPage = 25

// Index lists one intake's applications under review, defaulting to the
// latest intake and to those still waiting for a decision.
func Index(r *web.Request) *web.Response {
	if err := admissions.MayView(r); err != nil {
		return web.Fail(err)
	}
	filter, err := r.Query[Filter]()
	if err != nil {
		return web.Fail(err)
	}
	if !slices.Contains(Tabs, filter.Tab) {
		filter.Tab = Tabs[0]
	}
	visibleIntakes, err := admissions.VisibleIntakes(r)
	if err != nil {
		return web.Fail(err)
	}
	visible, err := admissions.VisibleApplications(r)
	if err != nil {
		return web.Fail(err)
	}
	intakes, err := model.Query[models.AdmissionIntake]().With("academic_year", "programmes.programme").Scope(visibleIntakes).
		WhereNe("status", models.IntakeDraft).OrderByDesc("created_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{"intakes": intakes, "intake": nil, "canManage": admissions.MayManage(r) == nil, "filter": filter}
	if len(intakes) == 0 {
		return inertia.Render("Students/Reviews", props)
	}
	intake := intakes[0]
	if i := slices.IndexFunc(intakes, func(in models.AdmissionIntake) bool { return in.ID == filter.Intake }); i >= 0 {
		intake = intakes[i]
	}
	filter.Intake = intake.ID

	statuses := make([]any, len(admissions.Reviewable))
	for i, s := range admissions.Reviewable {
		statuses[i] = s
	}
	queue := func(tab string) *model.Builder[models.Application] {
		query := model.Query[models.Application]().Scope(visible).WhereEq("admission_intake_id", intake.ID).WhereIn("status", statuses)
		if filter.Programme != 0 {
			query = query.WhereRaw("exists (select 1 from application_choices c where c.application_id = applications.id and c.programme_id = ?)", filter.Programme)
		}
		switch tab {
		case "to_review":
			query = query.WhereNull("decision")
		case "all":
		default:
			query = query.WhereEq("decision", tab)
		}

		return query
	}
	counts := map[string]int{}
	for _, tab := range Tabs {
		if counts[tab], err = queue(tab).Count(r); err != nil {
			return web.Fail(err)
		}
	}

	query := queue(filter.Tab).With("user", "choices.programme", "documents", "decided_by")
	if filter.Tab == "to_review" {
		query = query.OrderBy("submitted_at").OrderBy("id")
	} else {
		query = query.OrderByDesc("decided_at").OrderByDesc("id")
	}
	page, err := query.Paginate(r, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	programmes, err := programmesOf(r, intake)
	if err != nil {
		return web.Fail(err)
	}

	props["intake"], props["applications"], props["counts"], props["programmes"], props["filter"] = intake, page.Map(row), counts, programmes, filter
	props["faculties"] = []admissions.Readiness{}
	if props["canManage"] == true {
		if props["faculties"], err = admissions.ReadinessIn(r, intake.ID); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Students/Reviews", props)
}

func programmesOf(r *web.Request, intake models.AdmissionIntake) ([]Programme, error) {
	places, err := admissions.PlacesIn(r, intake.ID, nil)
	if err != nil {
		return nil, err
	}
	programmes := make([]Programme, 0, len(places))
	for _, p := range places {
		programme := Programme{Places: p}
		for _, offered := range intake.Programmes {
			if offered.ProgrammeID == p.ProgrammeID && offered.Programme != nil {
				programme.Name, programme.Code = offered.Programme.Name, offered.Programme.Code
			}
		}
		programmes = append(programmes, programme)
	}
	slices.SortFunc(programmes, func(a, b Programme) int { return strings.Compare(a.Code, b.Code) })

	return programmes, nil
}

func row(application models.Application) Row {
	row := Row{
		ID: application.ID, Number: application.Number, Status: application.Status, Documents: len(application.Documents),
		Decision: application.Decision, DecidedFor: application.DecisionProgrammeID, Note: application.DecisionNote,
		DecidedAt: application.DecidedAt, SubmittedAt: application.SubmittedAt,
	}
	if application.User != nil {
		row.Applicant = application.User.Name
	}
	if application.DecidedBy != nil {
		row.DecidedBy = application.DecidedBy.Name
	}
	if application.Exam != nil {
		exam := application.Exam.V
		row.Exam = &Exam{Kind: exam.Kind, Series: exam.Advanced.Series, Subjects: len(exam.Advanced.Subjects)}
	}
	for _, c := range application.Choices {
		if c.Programme != nil {
			row.Choices = append(row.Choices, Choice{Rank: c.Rank, ProgrammeID: c.ProgrammeID, Name: c.Programme.Name, Code: c.Programme.Code})
		}
	}
	slices.SortFunc(row.Choices, func(a, b Choice) int { return int(a.Rank) - int(b.Rank) })
	for _, d := range application.Documents {
		switch d.Status {
		case models.DocumentVerified:
			row.Verified++
		case models.DocumentRejected:
			row.Unclear++
		}
	}

	return row
}
