package feestructures

import (
	"context"
	"net/http"
	"slices"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/audit"
	"app/calendar"
	"app/fees"
	"app/models"
)

type Filters struct {
	Year int64 `json:"year"`
}

type row struct {
	models.FeeStructure
	Programmes int         `json:"programmes"`
	Required   fees.Totals `json:"required"`
}

type uncovered struct {
	ProgrammeID int64  `json:"programme_id" db:"programme_id"`
	Programme   string `json:"programme" db:"programme"`
	Level       int16  `json:"level" db:"level"`
}

// Index lists one academic year's fee structures, what each costs a
// Cameroonian student, and which programme levels none of them prices yet.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, access.Can(r, models.Finance, models.View)); err != nil {
		return web.Fail(err)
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

	visible, err := fees.Visible(r)
	if err != nil {
		return web.Fail(err)
	}
	counts := map[int64]int{}
	for _, y := range years {
		q, err := fees.Visible(r)
		if err != nil {
			return web.Fail(err)
		}
		if counts[y.ID], err = q.WhereEq("academic_year_id", y.ID).Count(r); err != nil {
			return web.Fail(err)
		}
	}

	rows := []row{}
	var gaps []uncovered
	var previous *models.AcademicYear
	if year != nil {
		structures, err := visible.With("items", "coverages", "faculty").
			WhereEq("academic_year_id", year.ID).OrderBy("name").Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, s := range structures {
			required, _ := fees.Required(s.Items)
			programmes := map[int64]bool{}
			for _, c := range s.Coverages {
				programmes[c.ProgrammeID] = true
			}
			s.Items, s.Coverages = nil, nil
			rows = append(rows, row{FeeStructure: s, Programmes: len(programmes), Required: required})
		}
		if gaps, err = Uncovered(r, year.ID); err != nil {
			return web.Fail(err)
		}
		if i := slices.IndexFunc(years, func(y models.AcademicYear) bool { return y.ID == year.ID }); i+1 < len(years) {
			previous = &years[i+1]
		}
	}

	canEdit, err := auth.Can(r, access.CanUniversityWide(r, models.Finance, models.Approve))
	if err != nil {
		return web.Fail(err)
	}
	faculties, err := model.Query[models.Faculty]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Money/FeeStructures", inertia.Props{
		"years":      years,
		"counts":     counts,
		"year":       year,
		"previous":   previous,
		"structures": rows,
		"uncovered":  gaps,
		"canEdit":    canEdit,
		"faculties":  faculties,
	})
}

func pickYear(ctx context.Context, years []models.AcademicYear, id int64) (*models.AcademicYear, error) {
	for i := range years {
		if years[i].ID == id {
			return &years[i], nil
		}
	}

	return calendar.Current(ctx)
}

// Uncovered lists the programme levels no structure of the year prices: their
// students can't be invoiced.
func Uncovered(ctx context.Context, yearID int64) ([]uncovered, error) {
	return db.Select[uncovered](ctx, `
		select p.id as programme_id, p.name as programme, l.level
		from programmes p
		cross join lateral generate_series(p.first_level, p.first_level + (p.duration_years - 1) * 100, 100) as l(level)
		where not exists (
			select 1 from fee_coverages c
			join fee_structures s on s.id = c.fee_structure_id
			where s.academic_year_id = ? and c.programme_id = p.id and c.level = l.level
		)
		order by p.name, l.level`, yearID)
}

type NewForm struct {
	AcademicYearID int64  `json:"academic_year_id"`
	Code           string `json:"code" transform:"uppercase"`
	Name           string `json:"name"`
	FacultyID      *int64 `json:"faculty_id"`
	// Template starts the structure with the state university standard.
	Template bool `json:"template"`
}

func (NewForm) Authorize(r *web.Request) error {
	return auth.Authorize(r, access.CanUniversityWide(r, models.Finance, models.Approve))
}

func (f *NewForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AcademicYearID, rule.Required, model.Exists[models.AcademicYear]()),
		rule.Field(&f.Code, rule.Required, rule.Max(20), rule.AlphaDash,
			model.Unique[models.FeeStructure]("code").Where("academic_year_id", f.AcademicYearID)),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.FacultyID, model.Exists[models.Faculty]()),
	)
}

// Store starts a draft structure, empty or from the state standard, and opens
// it in the editor.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewForm]()
	if err != nil {
		return web.Fail(err)
	}

	structure := models.FeeStructure{
		AcademicYearID: form.AcademicYearID, FacultyID: form.FacultyID, Code: form.Code, Name: form.Name,
		Status: models.FeeStructureDraft, CreatedByID: r.User[models.User]().ID,
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &structure); err != nil {
			return err
		}
		if !form.Template {
			return nil
		}
		for i, item := range standardItems() {
			item.FeeStructureID, item.Position = structure.ID, int16(i)
			if err := model.Create(ctx, &item); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return web.Fail(err)
	}
	if err := audit.Record(r, audit.Entry{Action: "fee_structure.created", Subject: subject(structure), After: structure}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(link(structure))
}

// standardItems is the state university standard: 50,000 XAF registration
// and 100,000 XAF tuition for Cameroonian students.
func standardItems() []models.FeeItem {
	note := "Due with the first instalment"
	return []models.FeeItem{
		{Name: "Registration", Note: &note, AmountNational: 50000, AmountCEMAC: 50000, AmountInternational: 75000},
		{Name: "Tuition", AmountNational: 100000, AmountCEMAC: 150000, AmountInternational: 350000},
	}
}

type step struct {
	Title string `json:"title"`
	Meta  string `json:"meta,omitempty"`
	State string `json:"state"`
}

type programmeOption struct {
	ID         int64   `json:"id"`
	Code       string  `json:"code"`
	Name       string  `json:"name"`
	Levels     []int16 `json:"levels"`
	FacultyID  int64   `json:"faculty_id"`
	Department string  `json:"department"`
}

type elsewhere struct {
	ProgrammeID int64  `json:"programme_id" db:"programme_id"`
	Level       int16  `json:"level" db:"level"`
	Code        string `json:"code" db:"code"`
}

// Show is one structure: the Bursar's editor while it is a draft or
// returned, and a read-only record for everyone else and once it is with
// the Vice-Chancellor.
func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, access.Can(r, models.Finance, models.View)); err != nil {
		return web.Fail(err)
	}
	structure, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Load(r, &structure, "academic_year.semesters", "faculty", "copied_from.academic_year", "items", "instalments", "coverages"); err != nil {
		return web.Fail(err)
	}
	slices.SortFunc(structure.Items, func(a, b models.FeeItem) int { return int(a.Position - b.Position) })
	slices.SortFunc(structure.Instalments, func(a, b models.FeeInstalment) int { return int(a.Position - b.Position) })

	problems, err := fees.Problems(r, structure)
	if err != nil {
		return web.Fail(err)
	}
	required, restricted := fees.Required(structure.Items)

	canEdit := fees.MayEdit(r, structure) == nil
	programmes := []programmeOption{}
	var others []elsewhere
	if canEdit {
		if programmes, err = programmeOptions(r); err != nil {
			return web.Fail(err)
		}
		if others, err = db.Select[elsewhere](r, `
			select c.programme_id, c.level, s.code from fee_coverages c
			join fee_structures s on s.id = c.fee_structure_id
			where s.academic_year_id = ? and s.id <> ?`, structure.AcademicYearID, structure.ID); err != nil {
			return web.Fail(err)
		}
	} else if programmes, err = coveredProgrammes(r, structure); err != nil {
		return web.Fail(err)
	}

	steps, err := approvalSteps(r, structure)
	if err != nil {
		return web.Fail(err)
	}
	history, err := audit.Trail(r, *subject(structure), 50)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Money/FeeStructure", inertia.Props{
		"structure":  structure,
		"problems":   problems,
		"required":   required,
		"restricted": restricted,
		"canEdit":    canEdit,
		"programmes": programmes,
		"elsewhere":  others,
		"holdBlocks": models.HoldBlocks,
		"steps":      steps,
		"history":    history,
	})
}

func find(r *web.Request) (models.FeeStructure, error) {
	id, err := strconv.ParseInt(r.PathValue("structure"), 10, 64)
	if err != nil {
		return models.FeeStructure{}, &web.Error{Status: http.StatusNotFound}
	}
	visible, err := fees.Visible(r)
	if err != nil {
		return models.FeeStructure{}, err
	}

	return visible.WhereEq("id", id).Sole(r)
}

func programmeOptions(ctx context.Context) ([]programmeOption, error) {
	programmes, err := model.Query[models.Programme]().With("department").OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}
	options := make([]programmeOption, len(programmes))
	for i, p := range programmes {
		options[i] = programmeOption{ID: p.ID, Code: p.Code, Name: p.Name, Levels: p.Levels()}
		if p.Department != nil {
			options[i].FacultyID, options[i].Department = p.Department.FacultyID, p.Department.Name
		}
	}

	return options, nil
}

func coveredProgrammes(ctx context.Context, structure models.FeeStructure) ([]programmeOption, error) {
	all, err := programmeOptions(ctx)
	if err != nil {
		return nil, err
	}

	return slices.DeleteFunc(all, func(p programmeOption) bool {
		return !slices.ContainsFunc(structure.Coverages, func(c models.FeeCoverage) bool { return c.ProgrammeID == p.ID })
	}), nil
}

func approvalSteps(ctx context.Context, structure models.FeeStructure) ([]step, error) {
	proposed := step{Title: "Proposed by the Bursar", State: "current"}
	approver := step{Title: "Vice-Chancellor approves", State: "upcoming"}
	invoices := step{Title: "Invoices go out", State: "upcoming"}
	if structure.InvoicesOn != nil {
		invoices.Meta = structure.InvoicesOn.Format("2 Jan 2006")
	}

	if structure.ApprovalRequestID != nil && !structure.Editable() {
		request, err := model.Query[models.ApprovalRequest]().With("submitted_by").WhereEq("id", *structure.ApprovalRequestID).Sole(ctx)
		if err != nil && !db.IsNotFound(err) {
			return nil, err
		}
		proposed.State = "done"
		if err == nil && request.SubmittedBy != nil {
			proposed.Meta = request.SubmittedBy.Name + " · " + request.SubmittedAt.Format("2 Jan 2006, 15:04")
		}
	}
	switch structure.Status {
	case models.FeeStructureSubmitted:
		approver.State = "current"
	case models.FeeStructureApproved:
		approver.State = "done"
		invoices.State = "current"
		if structure.InvoicesOn != nil && !date.Today(ctx).Before(*structure.InvoicesOn) {
			invoices.State = "done"
		}
	}

	return []step{proposed, approver, invoices}, nil
}

type Item struct {
	Name                string  `json:"name"`
	Note                *string `json:"note"`
	AmountNational      int64   `json:"amount_national"`
	AmountCEMAC         int64   `json:"amount_cemac"`
	AmountInternational int64   `json:"amount_international"`
	Optional            bool    `json:"optional"`
	OnlyProgrammeIDs    []int64 `json:"only_programme_ids"`
}

type Instalment struct {
	Name  string    `json:"name"`
	Share int16     `json:"share"`
	DueOn date.Date `json:"due_on"`
}

type Coverage struct {
	ProgrammeID int64 `json:"programme_id"`
	Level       int16 `json:"level"`
}

type Form struct {
	Name             string             `json:"name"`
	FacultyID        *int64             `json:"faculty_id"`
	Items            []Item             `json:"items"`
	Instalments      []Instalment       `json:"instalments"`
	Coverages        []Coverage         `json:"coverages"`
	PenaltyAmount    int64              `json:"penalty_amount"`
	PenaltyKind      string             `json:"penalty_kind"`
	PenaltyAfterDays int16              `json:"penalty_after_days"`
	PenaltyPer       string             `json:"penalty_per"`
	HoldGraceDays    int16              `json:"hold_grace_days"`
	HoldMinBalance   int64              `json:"hold_min_balance"`
	HoldBlocks       []models.HoldBlock `json:"hold_blocks"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.FacultyID, model.Exists[models.Faculty]()),
		rule.Field(&f.Items, rule.Max(40)),
		rule.Field(&f.Instalments, rule.Max(12)),
		rule.Field(&f.Coverages, rule.Max(2000)),
		rule.Field(&f.PenaltyAmount, rule.Between[int64](0, 100_000_000)),
		rule.Field(&f.PenaltyKind, rule.Required, rule.In("flat", "percent")),
		rule.Field(&f.PenaltyAfterDays, rule.Between[int16](0, 365)),
		rule.Field(&f.PenaltyPer, rule.Required, rule.In("instalment", "invoice")),
		rule.Field(&f.HoldGraceDays, rule.Between[int16](0, 365)),
		rule.Field(&f.HoldMinBalance, rule.Between[int64](0, 100_000_000)),
		rule.Field(&f.HoldBlocks, rule.Max(len(models.HoldBlocks)), rule.Each(rule.In(models.HoldBlocks...), rule.Distinct)),
	)
}

// Update saves the whole draft: items, instalments, programme levels,
// penalty and holds.
func Update(r *web.Request) *web.Response {
	structure, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := fees.MayEdit(r, structure); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if field, message := check(form); field != "" {
		return web.Invalid(field, message)
	}
	if form.PenaltyKind == "percent" && form.PenaltyAmount > 100 {
		return web.Invalid("penalty_amount", "A percentage penalty can't be more than 100%.")
	}
	if field, message, err := checkCoverage(r, form.Coverages); err != nil {
		return web.Fail(err)
	} else if field != "" {
		return web.Invalid(field, message)
	}

	before := structure
	err = fees.Change(r, structure, func(tx *web.Request) error {
		if err := model.Update(tx, &structure, db.Values{
			"name": form.Name, "faculty_id": form.FacultyID,
			"penalty_amount": form.PenaltyAmount, "penalty_kind": form.PenaltyKind,
			"penalty_after_days": form.PenaltyAfterDays, "penalty_per": form.PenaltyPer,
			"hold_grace_days": form.HoldGraceDays, "hold_min_balance": form.HoldMinBalance,
			"hold_blocks": db.NewJSON(form.HoldBlocks),
		}); err != nil {
			return err
		}

		return replaceRows(tx, structure.ID, form)
	})
	if err != nil {
		return web.Fail(err)
	}
	if err := audit.Record(r, audit.Entry{Action: "fee_structure.updated", Subject: subject(structure), Before: before, After: structure}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "feeStructureSaved")

	return web.Back()
}

func check(form Form) (string, string) {
	for _, item := range form.Items {
		switch {
		case item.Name == "" || len(item.Name) > 255:
			return "items", "Each fee item needs a name."
		case item.Note != nil && len(*item.Note) > 255:
			return "items", "Keep each item's note under 255 characters."
		case item.AmountNational < 0 || item.AmountCEMAC < 0 || item.AmountInternational < 0,
			item.AmountNational > 100_000_000 || item.AmountCEMAC > 100_000_000 || item.AmountInternational > 100_000_000:
			return "items", "Amounts must be between 0 and 100,000,000 XAF."
		case len(item.OnlyProgrammeIDs) > 200:
			return "items", "An item can be limited to at most 200 programmes."
		}
	}
	for _, instalment := range form.Instalments {
		switch {
		case instalment.Name == "" || len(instalment.Name) > 255:
			return "instalments", "Each instalment needs a name."
		case instalment.Share < 1 || instalment.Share > 100:
			return "instalments", "Each instalment's share must be from 1% to 100%."
		case instalment.DueOn.IsZero():
			return "instalments", "Each instalment needs a due date."
		}
	}

	return "", ""
}

// checkCoverage refuses a programme level the programme doesn't have.
func checkCoverage(ctx context.Context, coverages []Coverage) (string, string, error) {
	ids := make([]int64, 0, len(coverages))
	for _, c := range coverages {
		ids = append(ids, c.ProgrammeID)
	}
	programmes, err := model.Query[models.Programme]().WhereIn("id", ids).Get(ctx)
	if err != nil {
		return "", "", err
	}
	levels := map[int64][]int16{}
	for _, p := range programmes {
		levels[p.ID] = p.Levels()
	}
	seen := map[Coverage]bool{}
	for _, c := range coverages {
		if !slices.Contains(levels[c.ProgrammeID], c.Level) {
			return "coverages", "Choose levels the programme has.", nil
		}
		if seen[c] {
			return "coverages", "Each programme level can only be listed once.", nil
		}
		seen[c] = true
	}

	return "", "", nil
}

func replaceRows(ctx context.Context, id int64, form Form) error {
	for _, table := range []string{"fee_items", "fee_instalments", "fee_coverages"} {
		if _, err := db.Exec(ctx, "delete from "+table+" where fee_structure_id = ?", id); err != nil {
			return err
		}
	}
	for i, item := range form.Items {
		only := item.OnlyProgrammeIDs
		if only == nil {
			only = []int64{}
		}
		row := models.FeeItem{
			FeeStructureID: id, Name: item.Name, Note: item.Note, AmountNational: item.AmountNational,
			AmountCEMAC: item.AmountCEMAC, AmountInternational: item.AmountInternational,
			Optional: item.Optional, OnlyProgrammeIDs: db.NewJSON(only), Position: int16(i),
		}
		if err := model.Create(ctx, &row); err != nil {
			return err
		}
	}
	for i, instalment := range form.Instalments {
		row := models.FeeInstalment{FeeStructureID: id, Name: instalment.Name, Share: instalment.Share, DueOn: instalment.DueOn, Position: int16(i)}
		if err := model.Create(ctx, &row); err != nil {
			return err
		}
	}
	for _, coverage := range form.Coverages {
		row := models.FeeCoverage{FeeStructureID: id, ProgrammeID: coverage.ProgrammeID, Level: coverage.Level}
		if err := model.Create(ctx, &row); err != nil {
			return err
		}
	}

	return nil
}

// Destroy discards a draft that never went to the Vice-Chancellor.
func Destroy(r *web.Request) *web.Response {
	structure, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := fees.MayEdit(r, structure); err != nil {
		return web.Fail(err)
	}
	if structure.ApprovalRequestID != nil {
		return web.Fail(auth.Deny("This structure has been to the Vice-Chancellor, so it is kept for the record."))
	}

	err = fees.Change(r, structure, func(tx *web.Request) error {
		return model.Delete(tx, &structure)
	})
	if err != nil {
		return web.Fail(err)
	}
	if err := audit.Record(r, audit.Entry{Action: "fee_structure.discarded", Subject: subject(structure), Before: structure}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "feeStructureDiscarded")

	return web.Redirect("/staff/money/fee-structures?year=" + strconv.FormatInt(structure.AcademicYearID, 10))
}

func subject(structure models.FeeStructure) *audit.Subject {
	return &audit.Subject{Type: "fee_structure", ID: structure.ID}
}

func link(structure models.FeeStructure) string {
	return "/staff/money/fee-structures/" + strconv.FormatInt(structure.ID, 10)
}
