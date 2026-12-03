package scholarships

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/audit"
	"app/holds"
	"app/ledger"
	"app/models"
)

var (
	ErrNotEligible = errors.New("scholarships: a student isn't eligible for this scheme")
	ErrOverBudget  = errors.New("scholarships: the awards cost more than the budget left")
	ErrDecided     = errors.New("scholarships: the nomination is already decided")
)

// Candidate is a student invoiced for the scheme's year whose invoice
// matches the scheme's rules, with what the scheme would take off it.
type Candidate struct {
	UserID      int64           `json:"user_id" db:"user_id"`
	Name        string          `json:"name" db:"name"`
	InvoiceID   int64           `json:"invoice_id" db:"invoice_id"`
	Invoice     string          `json:"invoice" db:"invoice"`
	ProgrammeID *int64          `json:"programme_id" db:"programme_id"`
	Programme   *string         `json:"programme" db:"programme"`
	FacultyID   *int64          `json:"-" db:"faculty_id"`
	Level       *int16          `json:"level" db:"level"`
	Category    models.Category `json:"category" db:"category"`
	Amount      int64           `json:"amount" db:"-"`
	Partial     bool            `json:"partial" db:"-"`
	Award       *string         `json:"award" db:"-"`
	OtherAwards []string        `json:"other_awards" db:"-"`
	Unchecked   []string        `json:"unchecked" db:"-"`
}

// MayNominate allows Deans and finance staff to put students forward for an
// approved scheme; the Bursar approves.
func MayNominate(r *web.Request, scheme models.ScholarshipScheme) error {
	if err := auth.Authorize(r, access.Can(r, models.Finance, models.View)); err != nil {
		return err
	}
	if scheme.Status != models.SchemeApproved {
		return auth.Deny("Students can be nominated once the Vice-Chancellor approves the scheme.")
	}

	return nil
}

// MayDecide allows the Bursar and their deputy to approve awards.
func MayDecide(r *web.Request) error {
	return auth.Authorize(r, access.CanUniversityWide(r, models.Finance, models.Approve))
}

// Candidates lists the students within the active role's reach whose
// invoice for the scheme's year matches its rules. CGPA and gender aren't
// recorded yet, so rules on them are reported as unchecked rather than
// applied.
func Candidates(r *web.Request, scheme models.ScholarshipScheme) ([]Candidate, error) {
	active, err := access.Active(r)
	if err != nil {
		return nil, err
	}
	query := `
		select i.user_id, u.name, i.id as invoice_id, i.number as invoice, i.programme_id,
			p.name as programme, d.faculty_id, i.level, i.category
		from invoices i
		join users u on u.id = i.user_id
		join fee_structures s on s.id = i.fee_structure_id
		left join programmes p on p.id = i.programme_id
		left join departments d on d.id = p.department_id
		where i.academic_year_id = ? and i.status = 'open' and s.status = 'approved'`
	args := []any{scheme.AcademicYearID}
	reach, ok := within(active)
	if !ok {
		return []Candidate{}, nil
	}
	query += reach.sql
	args = append(args, reach.args...)
	rows, err := db.Select[Candidate](r, query+" order by u.name, i.id", args...)
	if err != nil {
		return nil, err
	}

	awards, err := model.Query[models.ScholarshipAward]().With("scheme").
		WhereIn("status", []any{models.AwardNominated, models.AwardApproved}).
		WhereIn("invoice_id", invoiceIDs(rows)).Get(r)
	if err != nil {
		return nil, err
	}

	loaded, err := model.Query[models.Invoice]().With("lines").WhereIn("id", invoiceIDs(rows)).Get(r)
	if err != nil {
		return nil, err
	}
	invoices := map[int64]models.Invoice{}
	for _, invoice := range loaded {
		invoices[invoice.ID] = invoice
	}

	candidates := []Candidate{}
	for _, c := range rows {
		unchecked, ok := matches(scheme, c)
		if !ok {
			continue
		}
		c.Unchecked, c.OtherAwards = unchecked, []string{}
		for _, a := range awards {
			switch {
			case a.InvoiceID != c.InvoiceID:
			case a.ScholarshipSchemeID == scheme.ID:
				status := string(a.Status)
				c.Award = &status
			case a.Status == models.AwardApproved && a.Scheme != nil:
				c.OtherAwards = append(c.OtherAwards, a.Scheme.Name)
			}
		}
		lines, full, err := Discount(r, scheme, invoices[c.InvoiceID])
		if err != nil {
			return nil, err
		}
		for _, l := range lines {
			c.Amount -= l.Amount
		}
		c.Partial = c.Amount < full
		if c.Amount > 0 || c.Award != nil {
			candidates = append(candidates, c)
		}
	}

	return candidates, nil
}

func invoiceIDs(rows []Candidate) []any {
	ids := make([]any, len(rows))
	for i, c := range rows {
		ids[i] = c.InvoiceID
	}
	if len(ids) == 0 {
		return []any{0}
	}

	return ids
}

// matches applies the rules the invoice can answer and names the ones it
// can't.
func matches(scheme models.ScholarshipScheme, c Candidate) ([]string, bool) {
	unchecked := []string{}
	for _, rule := range scheme.Conditions.V {
		switch rule.Field {
		case "level":
			want, err := strconv.ParseFloat(rule.Value, 64)
			if err != nil || c.Level == nil || !compare(float64(*c.Level), rule.Op, want) {
				return nil, false
			}
		case "faculty":
			if c.FacultyID == nil || strconv.FormatInt(*c.FacultyID, 10) != rule.Value {
				return nil, false
			}
		case "programme":
			if c.ProgrammeID == nil || strconv.FormatInt(*c.ProgrammeID, 10) != rule.Value {
				return nil, false
			}
		case "category":
			if string(c.Category) != rule.Value {
				return nil, false
			}
		default:
			unchecked = append(unchecked, rule.Field)
		}
	}

	return unchecked, true
}

func compare(have float64, op string, want float64) bool {
	switch op {
	case "gte":
		return have >= want
	case "lte":
		return have <= want
	default:
		return have == want
	}
}

// Discount is what the scheme takes off an invoice, as one discount line per
// instalment in proportion to what each instalment charges, along with the
// full amount before anything else already taken off. The discount never
// takes the invoice below zero.
func Discount(ctx context.Context, scheme models.ScholarshipScheme, invoice models.Invoice) ([]models.InvoiceLine, int64, error) {
	if invoice.FeeStructureID == nil || invoice.ProgrammeID == nil {
		return nil, 0, nil
	}
	items, err := model.Query[models.FeeItem]().WhereEq("fee_structure_id", *invoice.FeeStructureID).Get(ctx)
	if err != nil {
		return nil, 0, err
	}
	var covered int64
	for _, item := range items {
		if item.Optional || !slices.Contains(scheme.Covers.V, item.Name) ||
			(len(item.OnlyProgrammeIDs.V) > 0 && !slices.Contains(item.OnlyProgrammeIDs.V, *invoice.ProgrammeID)) {
			continue
		}
		covered += ledger.Amount(item, invoice.Category)
	}
	full := covered * scheme.Value / 100
	if scheme.Kind == models.SchemeFixed {
		full = min(scheme.Value, covered)
	}

	var charges []models.InvoiceLine
	var charged, left int64
	for _, line := range invoice.Lines {
		left += line.Amount
		if line.Kind == models.LineCharge && line.ScholarshipAwardID == nil {
			charges = append(charges, line)
			charged += line.Amount
		}
	}
	amount := max(0, min(full, left))
	if amount == 0 || charged == 0 {
		return nil, full, nil
	}

	slices.SortFunc(charges, func(a, b models.InvoiceLine) int { return int(a.Position - b.Position) })
	lines := make([]models.InvoiceLine, len(charges))
	var assigned int64
	for i, charge := range charges {
		share := amount * charge.Amount / charged
		if i == len(charges)-1 {
			share = amount - assigned
		}
		assigned += share
		note := scheme.Code
		lines[i] = models.InvoiceLine{
			Label: scheme.Name, Note: &note, Kind: models.LineDiscount, Amount: -share,
			DueOn: charge.DueOn, Position: charge.Position,
		}
	}

	return lines, full, nil
}

// Budget is what a scheme has awarded this year and what its cap leaves; a
// scheme with no cap has no limit.
type Budget struct {
	Cap  int64 `json:"cap"`
	Used int64 `json:"used"`
	Left int64 `json:"left"`
}

func BudgetOf(ctx context.Context, scheme models.ScholarshipScheme) (Budget, error) {
	type sum struct {
		Total int64 `db:"total"`
	}
	rows, err := db.Select[sum](ctx, "select coalesce(sum(amount), 0)::bigint as total from scholarship_awards where scholarship_scheme_id = ? and status = 'approved'", scheme.ID)
	if err != nil {
		return Budget{}, err
	}
	budget := Budget{Cap: scheme.BudgetCap, Used: rows[0].Total}
	if budget.Cap > 0 {
		budget.Left = max(0, budget.Cap-budget.Used)
	}

	return budget, nil
}

// Nominate puts students forward for a scheme in one batch for the Bursar.
func Nominate(r *web.Request, scheme models.ScholarshipScheme, userIDs []int64, note *string) (models.ScholarshipNomination, error) {
	var nomination models.ScholarshipNomination
	err := db.Transaction(r, func(ctx context.Context) error {
		tx := r.WithContext(ctx)
		current, err := model.Query[models.ScholarshipScheme]().WhereEq("id", scheme.ID).LockForUpdate().Sole(ctx)
		if err != nil {
			return err
		}
		if err := MayNominate(tx, current); err != nil {
			return err
		}
		candidates, err := Candidates(tx, current)
		if err != nil {
			return err
		}
		user := models.CurrentUser(tx)

		nomination = models.ScholarshipNomination{ScholarshipSchemeID: current.ID, NominatedByID: user.ID, Note: note, Status: models.NominationPending}
		if err := model.Create(ctx, &nomination); err != nil {
			return err
		}
		for _, id := range userIDs {
			i := slices.IndexFunc(candidates, func(c Candidate) bool { return c.UserID == id && c.Award == nil })
			if i < 0 {
				return ErrNotEligible
			}
			c := candidates[i]
			candidates = slices.Delete(candidates, i, i+1)
			award := models.ScholarshipAward{
				ScholarshipSchemeID: current.ID, ScholarshipNominationID: &nomination.ID,
				UserID: c.UserID, InvoiceID: c.InvoiceID, Amount: c.Amount, Status: models.AwardNominated,
			}
			if err := model.Create(ctx, &award); err != nil {
				return err
			}
		}

		return audit.Record(tx, audit.Entry{Action: "scholarship.nominated", Subject: subjectOf(current), After: map[string]any{"nomination": nomination.ID, "students": len(userIDs)}})
	})

	return nomination, err
}

// Decide approves the chosen awards of a nomination, which adds their
// discounts to the students' invoices, and returns the rest. Approvals must
// fit the budget left; the scheme's row is held so two decisions can't both
// spend it.
func Decide(r *web.Request, nomination models.ScholarshipNomination, approve []int64, comment *string) error {
	var students []int64
	err := db.Transaction(r, func(ctx context.Context) error {
		tx := r.WithContext(ctx)
		if err := MayDecide(tx); err != nil {
			return err
		}
		scheme, err := model.Query[models.ScholarshipScheme]().WhereEq("id", nomination.ScholarshipSchemeID).LockForUpdate().Sole(ctx)
		if err != nil {
			return err
		}
		current, err := model.Query[models.ScholarshipNomination]().With("awards").WhereEq("id", nomination.ID).LockForUpdate().Sole(ctx)
		if err != nil {
			return err
		}
		if current.Status != models.NominationPending {
			return ErrDecided
		}
		user := models.CurrentUser(tx)
		budget, err := BudgetOf(ctx, scheme)
		if err != nil {
			return err
		}

		now := date.Now(ctx)
		var spent int64
		for _, award := range current.Awards {
			if award.Status != models.AwardNominated {
				continue
			}
			if !slices.Contains(approve, award.ID) {
				if err := model.Update(ctx, &award, db.Values{"status": models.AwardReturned}); err != nil {
					return err
				}
				continue
			}
			invoice, err := model.Query[models.Invoice]().With("lines").WhereEq("id", award.InvoiceID).LockForUpdate().Sole(ctx)
			if err != nil {
				return err
			}
			lines, _, err := Discount(ctx, scheme, invoice)
			if err != nil {
				return err
			}
			var amount int64
			for i := range lines {
				lines[i].ScholarshipAwardID = &award.ID
				amount -= lines[i].Amount
			}
			spent += amount
			if budget.Cap > 0 && spent > budget.Left {
				return ErrOverBudget
			}
			if err := ledger.AddLines(ctx, invoice, lines, &user.ID); err != nil {
				return err
			}
			if err := model.Update(ctx, &award, db.Values{"status": models.AwardApproved, "amount": amount, "approved_by_id": user.ID, "approved_at": now}); err != nil {
				return err
			}
			students = append(students, award.UserID)
		}
		if err := model.Update(ctx, &current, db.Values{"status": models.NominationDecided, "decided_by_id": user.ID, "decided_at": now, "decision_comment": comment}); err != nil {
			return err
		}

		return audit.Record(tx, audit.Entry{Action: "scholarship.decided", Subject: subjectOf(scheme), After: map[string]any{"nomination": current.ID, "approved": len(students), "amount": spent, "comment": comment}})
	})
	if err != nil {
		return err
	}

	return reviewHolds(r, students)
}

// Revoke takes an approved award back for the whole year: the discount is
// charged again on the invoice and its amount returns to the budget.
func Revoke(r *web.Request, award models.ScholarshipAward, reason string) error {
	err := db.Transaction(r, func(ctx context.Context) error {
		tx := r.WithContext(ctx)
		if err := MayDecide(tx); err != nil {
			return err
		}
		current, err := model.Query[models.ScholarshipAward]().With("scheme").WhereEq("id", award.ID).LockForUpdate().Sole(ctx)
		if err != nil {
			return err
		}
		if current.Status != models.AwardApproved {
			return auth.Deny("Only an approved award can be revoked.")
		}
		user := models.CurrentUser(tx)
		invoice, err := model.Query[models.Invoice]().With("lines").WhereEq("id", current.InvoiceID).LockForUpdate().Sole(ctx)
		if err != nil {
			return err
		}

		var lines []models.InvoiceLine
		for _, line := range invoice.Lines {
			if line.Kind != models.LineDiscount || line.ScholarshipAwardID == nil || *line.ScholarshipAwardID != current.ID {
				continue
			}
			lines = append(lines, models.InvoiceLine{
				Label: current.Scheme.Name + " revoked", Note: &reason, Kind: models.LineCharge, Amount: -line.Amount,
				DueOn: line.DueOn, Position: line.Position, ScholarshipAwardID: &current.ID,
			})
		}
		if err := ledger.AddLines(ctx, invoice, lines, &user.ID); err != nil {
			return err
		}
		before := current
		if err := model.Update(ctx, &current, db.Values{"status": models.AwardRevoked, "revoked_by_id": user.ID, "revoked_at": date.Now(ctx), "revoke_reason": reason}); err != nil {
			return err
		}

		return audit.Record(tx, audit.Entry{Action: "scholarship.revoked", Subject: subjectOf(*current.Scheme), Before: before, After: current})
	})
	if err != nil {
		return err
	}

	return reviewHolds(r, []int64{award.UserID})
}

// reviewHolds lets a discount lift, or a revocation bring back, a fee hold.
func reviewHolds(ctx context.Context, students []int64) error {
	for _, id := range students {
		if err := holds.Review(ctx, id); err != nil {
			return err
		}
	}

	return nil
}

func subjectOf(scheme models.ScholarshipScheme) *audit.Subject {
	return &audit.Subject{Type: models.SchemeSubject, ID: scheme.ID}
}

// AwardRow is an award as lists show it.
type AwardRow struct {
	ID           int64              `json:"id" db:"id"`
	UserID       int64              `json:"user_id" db:"user_id"`
	Name         string             `json:"name" db:"name"`
	NominationID *int64             `json:"nomination_id" db:"nomination_id"`
	Invoice      string             `json:"invoice" db:"invoice"`
	Programme    *string            `json:"programme" db:"programme"`
	Level        *int16             `json:"level" db:"level"`
	Category     models.Category    `json:"category" db:"category"`
	Amount       int64              `json:"amount" db:"amount"`
	Status       models.AwardStatus `json:"status" db:"status"`
	ApprovedAt   *time.Time         `json:"approved_at" db:"approved_at"`
	RevokedAt    *time.Time         `json:"revoked_at" db:"revoked_at"`
	RevokeReason *string            `json:"revoke_reason" db:"revoke_reason"`
}

// Awards lists a scheme's awards, or one nomination's, by student name.
func Awards(r *web.Request, schemeID int64, nominationID *int64) ([]AwardRow, error) {
	active, err := access.Active(r)
	if err != nil {
		return nil, err
	}
	reach, ok := within(active)
	if !ok {
		return []AwardRow{}, nil
	}
	query := `
		select a.id, a.user_id, u.name, a.scholarship_nomination_id as nomination_id, i.number as invoice,
			p.name as programme, i.level, i.category, a.amount, a.status, a.approved_at, a.revoked_at, a.revoke_reason
		from scholarship_awards a
		join users u on u.id = a.user_id
		join invoices i on i.id = a.invoice_id
		left join programmes p on p.id = i.programme_id
		left join departments d on d.id = p.department_id
		where a.scholarship_scheme_id = ?` + reach.sql
	args := append([]any{schemeID}, reach.args...)
	if nominationID != nil {
		query += " and a.scholarship_nomination_id = ?"
		args = append(args, *nominationID)
	}

	return db.Select[AwardRow](r, query+" order by u.name, a.id", args...)
}

type clause struct {
	sql  string
	args []any
}

// within limits student rows, joined to their programme's department as d,
// to the active role's reach: everyone university-wide, a faculty's or a
// department's own students below that, and nobody for any other scope.
func within(active *models.RoleAssignment) (clause, bool) {
	switch {
	case active == nil:
		return clause{}, false
	case active.ScopeType == models.ScopeUniversity:
		return clause{}, true
	case active.ScopeType == models.ScopeFaculty && active.ScopeID != nil:
		return clause{" and d.faculty_id = ?", []any{*active.ScopeID}}, true
	case active.ScopeType == models.ScopeDepartment && active.ScopeID != nil:
		return clause{" and d.id = ?", []any{*active.ScopeID}}, true
	default:
		return clause{}, false
	}
}
