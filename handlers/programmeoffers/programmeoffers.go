// Package programmeoffers lists one programme's offers in an intake, by
// where each stands, and opens one offer's detail.
package programmeoffers

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"app/admissions"
	"app/audit"
	"app/models"
)

type Filter struct {
	Intake int64  `json:"intake"`
	Tab    string `json:"tab"`
	Search string `json:"q"`
	Offer  int64  `json:"offer"`
}

// Tabs are the offers by status, and the programme's waiting list.
var Tabs = []string{"pending", "accepted", "declined", "lapsed", "waitlist"}

const perPage = 25

// Row is one offer in the list.
type Row struct {
	ID            int64              `json:"id"`
	ApplicationID int64              `json:"application_id"`
	Number        *string            `json:"number"`
	Applicant     string             `json:"applicant"`
	Reference     *string            `json:"reference"`
	Status        models.OfferStatus `json:"status"`
	ExpiresAt     time.Time          `json:"expires_at"`
	AcceptedAt    *time.Time         `json:"accepted_at"`
	DeclinedAt    *time.Time         `json:"declined_at"`
	DeclineReason *string            `json:"decline_reason"`
	LapsedAt      *time.Time         `json:"lapsed_at"`
	ReleasedAt    *time.Time         `json:"released_at"`
	Payment       *models.Payment    `json:"payment"`
}

// Waiting is one application on the programme's waiting list, with its
// rank and the place offered from the list, if any.
type Waiting struct {
	Rank          int                 `json:"rank"`
	ApplicationID int64               `json:"application_id"`
	Number        *string             `json:"number"`
	Applicant     string              `json:"applicant"`
	DecidedAt     *time.Time          `json:"decided_at"`
	Offer         *models.OfferStatus `json:"offer"`
	OfferID       *int64              `json:"offer_id"`
	ExpiresAt     *time.Time          `json:"expires_at"`
}

// Detail is one offer opened in the drawer.
type Detail struct {
	Row
	Rank    int16          `json:"rank"`
	SentAt  *time.Time     `json:"sent_at"`
	Code    *string        `json:"code"`
	Created time.Time      `json:"created_at"`
	Trail   []audit.Change `json:"trail"`
}

// Index lists the programme's offers on one tab, 25 at a time.
func Index(r *web.Request) *web.Response {
	if err := admissions.MayView(r); err != nil {
		return web.Fail(err)
	}
	programmeID, err := strconv.ParseInt(r.PathValue("programme"), 10, 64)
	if err != nil {
		return web.Fail(&web.Error{Status: http.StatusNotFound})
	}
	filter, err := r.Query[Filter]()
	if err != nil {
		return web.Fail(err)
	}
	if !slices.Contains(Tabs, filter.Tab) {
		filter.Tab = Tabs[0]
	}
	_, intake, err := admissions.IntakesWithOffers(r, filter.Intake)
	if err != nil {
		return web.Fail(err)
	}
	if intake == nil {
		return web.Fail(&web.Error{Status: http.StatusNotFound})
	}
	filter.Intake = intake.ID
	standings, err := admissions.StandingsIn(r, intake.ID)
	if err != nil {
		return web.Fail(err)
	}
	i := slices.IndexFunc(standings, func(s admissions.Standing) bool { return s.ProgrammeID == programmeID })
	if i < 0 {
		return web.Fail(&web.Error{Status: http.StatusNotFound})
	}
	standing := standings[i]
	visible, err := admissions.VisibleOffers(r)
	if err != nil {
		return web.Fail(err)
	}
	inIntake := func() *model.Builder[models.Offer] {
		query := model.Query[models.Offer]().Scope(visible).WhereEq("programme_id", programmeID).
			WhereRaw("application_id in (select id from applications where admission_intake_id = ?)", intake.ID)
		if search := strings.TrimSpace(filter.Search); search != "" {
			like := "%" + search + "%"
			query = query.WhereRaw(`application_id in (select a.id from applications a join users u on u.id = a.user_id
				where u.name ilike ? or a.number ilike ?
				or exists (select 1 from decision_letters l where l.application_id = a.id and l.reference ilike ?))`, like, like, like)
		}

		return query
	}

	props := inertia.Props{
		"intake": intake, "programme": standing, "filter": filter, "today": date.Today(r),
		"counts":    map[string]int{"pending": standing.Pending, "accepted": standing.Accepted, "declined": standing.Declined, "lapsed": standing.Lapsed, "waitlist": standing.Waitlist},
		"canManage": admissions.MayManage(r) == nil,
		"offer":     nil,
	}
	listed, err := admissions.OnWaitlist(intake.ID, programmeID).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	waiting, err := admissions.NextOnWaitlist(intake.ID, programmeID).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	props["counts"].(map[string]int)["waitlist"] = listed
	props["sendable"] = min(standing.Open, waiting)
	props["next"] = []Waiting{}
	if n := props["sendable"].(int); n > 0 {
		next, err := admissions.NextOnWaitlist(intake.ID, programmeID).With("user").Limit(n).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		queued := make([]Waiting, len(next))
		for i, a := range next {
			queued[i] = Waiting{ApplicationID: a.ID, Number: a.Number}
			if a.User != nil {
				queued[i].Applicant = a.User.Name
			}
		}
		props["next"] = queued
	}
	props["window"] = admissions.WaitlistWindow.Hours()
	if filter.Tab == "waitlist" {
		page, err := waitlist(r, intake.ID, programmeID, filter.Search)
		if err != nil {
			return web.Fail(err)
		}
		props["rows"] = page
	} else {
		query := inIntake().WhereEq("status", filter.Tab).With("payment", "application.user")
		switch filter.Tab {
		case "accepted":
			query = query.OrderByDesc("accepted_at")
		case "declined":
			query = query.OrderByDesc("declined_at")
		case "lapsed":
			query = query.OrderByRaw("released_at is not null").OrderByDesc("lapsed_at")
		default:
			query = query.OrderBy("expires_at")
		}
		page, err := query.OrderBy("id").Paginate(r, r.Page(perPage))
		if err != nil {
			return web.Fail(err)
		}
		references, err := letters(r, page.Items())
		if err != nil {
			return web.Fail(err)
		}
		props["rows"] = page.Map(func(offer models.Offer) Row { return row(offer, references) })
	}
	if filter.Offer != 0 {
		detail, err := detail(r, inIntake(), filter.Offer)
		if err != nil {
			return web.Fail(err)
		}
		props["offer"] = detail
	}

	return inertia.Render("Students/ProgrammeOffers", props)
}

func waitlist(r *web.Request, intakeID, programmeID int64, search string) (*pagination.Paginator[Waiting], error) {
	query := admissions.OnWaitlist(intakeID, programmeID).With("user")
	if search = strings.TrimSpace(search); search != "" {
		like := "%" + search + "%"
		query = query.WhereRaw("(number ilike ? or user_id in (select id from users where name ilike ?))", like, like)
	}
	page, err := query.Paginate(r, r.Page(perPage))
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(page.Items()))
	for _, a := range page.Items() {
		ids = append(ids, a.ID)
	}
	ranks := map[int64]int{}
	offers := map[int64]models.Offer{}
	if len(ids) > 0 {
		type ranked struct {
			ID   int64 `db:"id"`
			Rank int   `db:"rank"`
		}
		rows, err := db.Select[ranked](r, `select id, rank from (
				select id, row_number() over (order by decided_at, id) as rank from applications
				where admission_intake_id = ? and decision = ? and decision_programme_id = ? and status in (?, ?)
			) ranked where id = any(?)`,
			intakeID, models.DecisionWaitlisted, programmeID, models.ApplicationWaitlisted, models.ApplicationAdmitted, ids)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			ranks[row.ID] = row.Rank
		}
		found, err := model.Query[models.Offer]().WhereIn("application_id", ids).Get(r)
		if err != nil {
			return nil, err
		}
		for _, o := range found {
			offers[o.ApplicationID] = o
		}
	}

	return page.Map(func(a models.Application) Waiting {
		w := Waiting{Rank: ranks[a.ID], ApplicationID: a.ID, Number: a.Number, DecidedAt: a.DecidedAt}
		if a.User != nil {
			w.Applicant = a.User.Name
		}
		if o, ok := offers[a.ID]; ok {
			w.Offer, w.OfferID, w.ExpiresAt = &o.Status, &o.ID, &o.ExpiresAt
		}
		return w
	}), nil
}

func letters(r *web.Request, offers []models.Offer) (map[int64]models.DecisionLetter, error) {
	ids := make([]int64, len(offers))
	for i, o := range offers {
		ids[i] = o.ApplicationID
	}
	byApplication := map[int64]models.DecisionLetter{}
	if len(ids) == 0 {
		return byApplication, nil
	}
	found, err := model.Query[models.DecisionLetter]().WhereIn("application_id", ids).OrderBy("sent_at").Get(r)
	for _, l := range found {
		byApplication[l.ApplicationID] = l
	}

	return byApplication, err
}

func row(offer models.Offer, letters map[int64]models.DecisionLetter) Row {
	row := Row{
		ID: offer.ID, ApplicationID: offer.ApplicationID, Status: offer.Status, ExpiresAt: offer.ExpiresAt,
		AcceptedAt: offer.AcceptedAt, DeclinedAt: offer.DeclinedAt, DeclineReason: offer.DeclineReason,
		LapsedAt: offer.LapsedAt, ReleasedAt: offer.ReleasedAt, Payment: offer.Payment,
	}
	if offer.Application != nil {
		row.Number = offer.Application.Number
		if offer.Application.User != nil {
			row.Applicant = offer.Application.User.Name
		}
	}
	if letter, ok := letters[offer.ApplicationID]; ok {
		row.Reference = &letter.Reference
	}

	return row
}

func detail(r *web.Request, query *model.Builder[models.Offer], id int64) (*Detail, error) {
	offer, err := query.With("payment", "application.user", "application.choices").WhereEq("id", id).First(r)
	if db.IsNotFound(err) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	references, err := letters(r, []models.Offer{offer})
	if err != nil {
		return nil, err
	}
	detail := &Detail{Row: row(offer, references), Created: offer.CreatedAt}
	if letter, ok := references[offer.ApplicationID]; ok {
		detail.SentAt, detail.Code = &letter.SentAt, &letter.VerificationCode
	}
	if offer.Application != nil {
		for _, c := range offer.Application.Choices {
			if c.ProgrammeID == offer.ProgrammeID {
				detail.Rank = c.Rank
			}
		}
	}
	if detail.Trail, err = audit.Trail(r, audit.Subject{Type: admissions.OfferSubject, ID: offer.ID}, 20); err != nil {
		return nil, err
	}

	return detail, nil
}
