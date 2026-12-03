package scholarshipschemes

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/audit"
	"app/calendar"
	"app/models"
	"app/scholarships"
)

type Filters struct {
	Year int64 `json:"year"`
}

type option struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// Index lists one academic year's schemes. Staff without finance access see
// who runs scholarships instead.
func Index(r *web.Request) *web.Response {
	canView, err := auth.Can(r, access.Can(r, models.Finance, models.View))
	if err != nil {
		return web.Fail(err)
	}
	if !canView {
		return inertia.Render("Money/Scholarships", inertia.Props{"locked": true})
	}
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	years, err := model.Query[models.AcademicYear]().OrderByDesc("starts_on").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	year, err := pickYear(r, years, filters.Year)
	if err != nil {
		return web.Fail(err)
	}

	counts := map[int64]int{}
	type count struct {
		YearID int64 `db:"academic_year_id"`
		N      int   `db:"n"`
	}
	rows, err := db.Select[count](r, "select academic_year_id, count(*) as n from scholarship_schemes group by academic_year_id")
	if err != nil {
		return web.Fail(err)
	}
	for _, c := range rows {
		counts[c.YearID] = c.N
	}

	schemes := []models.ScholarshipScheme{}
	if year != nil {
		if schemes, err = model.Query[models.ScholarshipScheme]().WhereEq("academic_year_id", year.ID).OrderBy("name").Get(r); err != nil {
			return web.Fail(err)
		}
	}

	props, err := formOptions(r, year)
	if err != nil {
		return web.Fail(err)
	}
	props["years"], props["year"], props["counts"], props["schemes"] = years, year, counts, schemes

	return inertia.Render("Money/Scholarships", props)
}

func pickYear(ctx context.Context, years []models.AcademicYear, id int64) (*models.AcademicYear, error) {
	for i := range years {
		if years[i].ID == id {
			return &years[i], nil
		}
	}

	return calendar.Current(ctx)
}

// formOptions is what the scheme drawer offers: the fee items the year's
// structures charge, and the faculties and programmes rules can name.
func formOptions(r *web.Request, year *models.AcademicYear) (inertia.Props, error) {
	canEdit, err := auth.Can(r, access.CanUniversityWide(r, models.Finance, models.Approve))
	if err != nil {
		return nil, err
	}

	items := []string{}
	if year != nil {
		type name struct {
			Name string `db:"name"`
		}
		names, err := db.Select[name](r, `
			select distinct i.name from fee_items i
			join fee_structures s on s.id = i.fee_structure_id
			where s.academic_year_id = ? order by i.name`, year.ID)
		if err != nil {
			return nil, err
		}
		for _, n := range names {
			items = append(items, n.Name)
		}
	}

	faculties, err := model.Query[models.Faculty]().OrderBy("name").Get(r)
	if err != nil {
		return nil, err
	}
	programmes, err := model.Query[models.Programme]().OrderBy("name").Get(r)
	if err != nil {
		return nil, err
	}
	facultyOptions := make([]option, len(faculties))
	for i, f := range faculties {
		facultyOptions[i] = option{f.ID, f.Code, f.Name}
	}
	programmeOptions := make([]option, len(programmes))
	for i, p := range programmes {
		programmeOptions[i] = option{p.ID, p.Code, p.Name}
	}

	return inertia.Props{
		"canEdit":    canEdit,
		"feeItems":   items,
		"faculties":  facultyOptions,
		"programmes": programmeOptions,
	}, nil
}

type Form struct {
	AcademicYearID  int64               `json:"academic_year_id"`
	Name            string              `json:"name"`
	Kind            models.SchemeKind   `json:"kind"`
	Value           int64               `json:"value"`
	Covers          []string            `json:"covers"`
	CoversPenalties bool                `json:"covers_penalties"`
	Conditions      []models.SchemeRule `json:"rules"`
	Renewal         string              `json:"renewal"`
	BudgetCap       int64               `json:"budget_cap"`
	Sponsor         *string             `json:"sponsor"`
	// Submit sends the scheme to the Vice-Chancellor once it is saved.
	Submit bool `json:"submit"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Kind, rule.Required, rule.In(models.SchemePercentage, models.SchemeFixed, models.SchemeFull)),
		rule.Field(&f.Covers, rule.Max(20), rule.Each(rule.Required, rule.Max(255), rule.Distinct)),
		rule.Field(&f.Conditions, rule.Max(10)),
		rule.Field(&f.Renewal, rule.Required, rule.In(models.SchemeRenewals...)),
		rule.Field(&f.BudgetCap, rule.Between[int64](0, 100_000_000_000)),
		rule.Field(&f.Sponsor, rule.Max(255)),
	)
}

// check covers what the rules above can't: the value for the kind, at least
// one fee covered, well-formed eligibility rules, and a budget that pays for
// at least one fixed award.
func check(form *Form) (string, string) {
	switch form.Kind {
	case models.SchemeFull:
		form.Value = 100
	case models.SchemePercentage:
		if form.Value < 1 || form.Value > 100 {
			return "value", "A percentage must be from 1% to 100%."
		}
	case models.SchemeFixed:
		if form.Value < 1 || form.Value > 100_000_000 {
			return "value", "An amount must be from 1 to 100,000,000 XAF."
		}
		if form.BudgetCap < form.Value {
			return "budget_cap", fmt.Sprintf("Below one award (%d XAF).", form.Value)
		}
	}
	if len(form.Covers) == 0 && !form.CoversPenalties {
		return "covers", "Choose at least one fee the scheme takes off."
	}
	for _, r := range form.Conditions {
		switch {
		case !slices.Contains(models.SchemeRuleFields, r.Field) || !slices.Contains(models.SchemeRuleOps, r.Op):
			return "rules", "Choose what each condition checks."
		case r.Value == "" || len(r.Value) > 50:
			return "rules", "Give each condition a value."
		case r.Field == "cgpa" || r.Field == "level":
			if n, err := strconv.ParseFloat(r.Value, 64); err != nil || n < 0 || (r.Field == "cgpa" && n > 4) {
				return "rules", "CGPA is from 0 to 4 and a level is a number such as 300."
			}
		}
	}
	if form.Sponsor != nil && *form.Sponsor == "" {
		form.Sponsor = nil
	}

	return "", ""
}

func (form Form) scheme() models.ScholarshipScheme {
	covers := form.Covers
	if covers == nil {
		covers = []string{}
	}
	rules := form.Conditions
	if rules == nil {
		rules = []models.SchemeRule{}
	}

	return models.ScholarshipScheme{
		Name: form.Name, Kind: form.Kind, Value: form.Value, Covers: db.NewJSON(covers),
		CoversPenalties: form.CoversPenalties, Conditions: db.NewJSON(rules), Renewal: models.SchemeRenewal(form.Renewal),
		BudgetCap: form.BudgetCap, Sponsor: form.Sponsor,
	}
}

func (form Form) values() db.Values {
	s := form.scheme()

	return db.Values{
		"name": s.Name, "kind": s.Kind, "value": s.Value, "covers": s.Covers,
		"covers_penalties": s.CoversPenalties, "rules": s.Conditions, "renewal": s.Renewal,
		"budget_cap": s.BudgetCap, "sponsor": s.Sponsor,
	}
}

// Store saves a new draft scheme, and sends it to the Vice-Chancellor when
// asked.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, access.CanUniversityWide(r, models.Finance, models.Approve)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if exists, err := model.Query[models.AcademicYear]().WhereEq("id", form.AcademicYearID).Exists(r); err != nil {
		return web.Fail(err)
	} else if !exists {
		return web.Invalid("academic_year_id", "Choose an academic year.")
	}
	if field, message := check(&form); field != "" {
		return web.Invalid(field, message)
	}

	var scheme models.ScholarshipScheme
	err = db.Transaction(r, func(ctx context.Context) error {
		code, err := scholarships.Code(ctx, form.AcademicYearID, form.Name)
		if err != nil {
			return err
		}
		scheme = form.scheme()
		scheme.AcademicYearID, scheme.Code, scheme.Status, scheme.CreatedByID = form.AcademicYearID, code, models.SchemeDraft, r.User[models.User]().ID
		if err := model.Create(ctx, &scheme); err != nil {
			return err
		}

		return audit.Record(r.WithContext(ctx), audit.Entry{Action: "scholarship_scheme.created", Subject: subject(scheme), After: scheme})
	})
	if err != nil {
		return web.Fail(err)
	}
	if form.Submit {
		if err := scholarships.Submit(r, scheme, nil); err != nil {
			return web.Fail(err)
		}
	}
	inertia.Flash(r, "status", map[bool]string{true: "schemeSubmitted", false: "schemeSaved"}[form.Submit])

	return web.Redirect(scholarships.Link(scheme))
}

type step struct {
	Title string `json:"title"`
	Meta  string `json:"meta,omitempty"`
	State string `json:"state"`
}

// Show is one scheme: its settings, where it is in approval, and its
// history.
func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, access.Can(r, models.Finance, models.View)); err != nil {
		return web.Fail(err)
	}
	scheme, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Load(r, &scheme, "academic_year"); err != nil {
		return web.Fail(err)
	}

	props, err := formOptions(r, scheme.AcademicYear)
	if err != nil {
		return web.Fail(err)
	}
	props["canEdit"] = scholarships.MayEdit(r, scheme) == nil
	if props["steps"], err = approvalSteps(r, scheme); err != nil {
		return web.Fail(err)
	}
	if props["history"], err = audit.Trail(r, *subject(scheme), 50); err != nil {
		return web.Fail(err)
	}
	awards, err := scholarships.Awards(r, scheme.ID, nil)
	if err != nil {
		return web.Fail(err)
	}
	batches := []any{0}
	for _, a := range awards {
		if a.NominationID != nil {
			batches = append(batches, *a.NominationID)
		}
	}
	nominations, err := model.Query[models.ScholarshipNomination]().With("nominated_by", "awards").
		WhereIn("id", batches).OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for i := range nominations {
		nominations[i].Awards = slices.DeleteFunc(nominations[i].Awards, func(award models.ScholarshipAward) bool {
			return !slices.ContainsFunc(awards, func(row scholarships.AwardRow) bool { return row.ID == award.ID })
		})
	}
	props["awards"], props["nominations"] = awards, nominations
	if props["budget"], err = scholarships.BudgetOf(r, scheme); err != nil {
		return web.Fail(err)
	}
	props["canNominate"] = scholarships.MayNominate(r, scheme) == nil
	props["canRevoke"] = scholarships.MayDecide(r) == nil
	props["scheme"] = scheme

	return inertia.Render("Money/Scholarship", props)
}

func find(r *web.Request) (models.ScholarshipScheme, error) {
	id, err := strconv.ParseInt(r.PathValue("scheme"), 10, 64)
	if err != nil {
		return models.ScholarshipScheme{}, &web.Error{Status: http.StatusNotFound}
	}

	return model.Query[models.ScholarshipScheme]().WhereEq("id", id).Sole(r)
}

func approvalSteps(ctx context.Context, scheme models.ScholarshipScheme) ([]step, error) {
	proposed := step{Title: "Proposed by the Bursar", State: "current"}
	approver := step{Title: "Vice-Chancellor approves", State: "upcoming"}
	if scheme.ApprovalRequestID != nil && !scheme.Editable() {
		request, err := model.Query[models.ApprovalRequest]().With("submitted_by").WhereEq("id", *scheme.ApprovalRequestID).Sole(ctx)
		if err != nil && !db.IsNotFound(err) {
			return nil, err
		}
		proposed.State = "done"
		if err == nil && request.SubmittedBy != nil {
			proposed.Meta = request.SubmittedBy.Name + " · " + request.SubmittedAt.Format("2 Jan 2006, 15:04")
		}
	}
	switch scheme.Status {
	case models.SchemeSubmitted:
		approver.State = "current"
	case models.SchemeApproved:
		approver.State = "done"
	}

	return []step{proposed, approver}, nil
}

// Update saves a draft or returned scheme, and sends it to the
// Vice-Chancellor when asked.
func Update(r *web.Request) *web.Response {
	scheme, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := scholarships.MayEdit(r, scheme); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if field, message := check(&form); field != "" {
		return web.Invalid(field, message)
	}

	before := scheme
	err = scholarships.Change(r, scheme, func(tx *web.Request, current models.ScholarshipScheme) error {
		scheme = current
		if err := model.Update(tx, &scheme, form.values()); err != nil {
			return err
		}

		return audit.Record(tx, audit.Entry{Action: "scholarship_scheme.updated", Subject: subject(scheme), Before: before, After: scheme})
	})
	if err != nil {
		return web.Fail(err)
	}
	if form.Submit {
		if err := scholarships.Submit(r, scheme, nil); err != nil {
			return web.Fail(err)
		}
	}
	inertia.Flash(r, "status", map[bool]string{true: "schemeSubmitted", false: "schemeSaved"}[form.Submit])

	return web.Back()
}

// Destroy discards a draft that never went to the Vice-Chancellor.
func Destroy(r *web.Request) *web.Response {
	scheme, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := scholarships.MayEdit(r, scheme); err != nil {
		return web.Fail(err)
	}
	if scheme.ApprovalRequestID != nil {
		return web.Fail(auth.Deny("This scheme has been to the Vice-Chancellor, so it is kept for the record."))
	}

	err = scholarships.Change(r, scheme, func(tx *web.Request, current models.ScholarshipScheme) error {
		if err := model.Delete(tx, &current); err != nil {
			return err
		}

		return audit.Record(tx, audit.Entry{Action: "scholarship_scheme.discarded", Subject: subject(current), Before: current})
	})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "schemeDiscarded")

	return web.Redirect("/staff/money/scholarships?year=" + strconv.FormatInt(scheme.AcademicYearID, 10))
}

func subject(scheme models.ScholarshipScheme) *audit.Subject {
	return &audit.Subject{Type: "scholarship_scheme", ID: scheme.ID}
}
