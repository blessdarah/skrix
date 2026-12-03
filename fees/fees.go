// Package fees governs fee structures: the Bursar drafts what each programme
// level pays per student category, and the Vice-Chancellor approves it
// before any invoice goes out. An approved structure never changes.
package fees

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/approvals"
	"app/models"
)

// Problem is one thing that stops a structure being submitted, and the
// editor tab where it is fixed.
type Problem struct {
	Tab     string `json:"tab"`
	Message string `json:"message"`
}

// IncompleteError says why a structure isn't ready to submit.
type IncompleteError struct {
	Problems []Problem
}

func (e *IncompleteError) Error() string {
	messages := make([]string, len(e.Problems))
	for i, p := range e.Problems {
		messages[i] = p.Message
	}

	return "fees: " + strings.Join(messages, " ")
}

// Totals is what a student of each category owes for a year.
type Totals struct {
	National      int64 `json:"national"`
	CEMAC         int64 `json:"cemac"`
	International int64 `json:"international"`
}

func (t *Totals) add(item models.FeeItem) {
	t.National += item.AmountNational
	t.CEMAC += item.AmountCEMAC
	t.International += item.AmountInternational
}

// Required sums the items every covered student pays; Restricted adds the
// items only some programmes pay. Optional items are billed separately.
func Required(items []models.FeeItem) (required, restricted Totals) {
	for _, item := range items {
		if item.Optional {
			continue
		}
		if len(item.OnlyProgrammeIDs.V) == 0 {
			required.add(item)
		}
		restricted.add(item)
	}

	return required, restricted
}

// MayEdit allows changes while a structure is a draft or returned, by
// university-wide finance approvers: the Bursar and their deputy.
func MayEdit(r *web.Request, structure models.FeeStructure) error {
	if err := auth.Authorize(r, access.CanUniversityWide(r, models.Finance, models.Approve)); err != nil {
		return err
	}
	if !structure.Editable() {
		return auth.Deny("This fee structure is with the Vice-Chancellor or approved, so it can't change.")
	}

	return nil
}

// Change applies an edit while holding the structure's row, so an edit and a
// submit can't interleave.
func Change(r *web.Request, structure models.FeeStructure, edit func(tx *web.Request) error) error {
	return db.Transaction(r, func(ctx context.Context) error {
		tx := r.WithContext(ctx)
		current, err := model.Query[models.FeeStructure]().WhereEq("id", structure.ID).LockForUpdate().Sole(ctx)
		if err != nil {
			return err
		}
		if err := MayEdit(tx, current); err != nil {
			return err
		}

		return edit(tx)
	})
}

// Chain is who approves a fee structure: the Vice-Chancellor.
func Chain() []models.ApprovalStep {
	return []models.ApprovalStep{
		{Label: "Vice-Chancellor", RoleKey: "vice_chancellor", ScopeType: models.ScopeUniversity},
	}
}

// Submit sends a draft to the Vice-Chancellor, or a returned structure back,
// with the date its invoices go out once approved.
func Submit(r *web.Request, structure models.FeeStructure, invoicesOn date.Date, comment *string) error {
	return db.Transaction(r, func(ctx context.Context) error {
		tx := r.WithContext(ctx)
		current, err := model.Query[models.FeeStructure]().WhereEq("id", structure.ID).LockForUpdate().Sole(ctx)
		if err != nil {
			return err
		}
		if err := MayEdit(tx, current); err != nil {
			return err
		}
		if problems, err := Problems(ctx, current); err != nil {
			return err
		} else if len(problems) > 0 {
			return &IncompleteError{Problems: problems}
		}
		if err := model.Update(ctx, &current, db.Values{"invoices_on": invoicesOn}); err != nil {
			return err
		}

		if current.Status == models.FeeStructureReturned && current.ApprovalRequestID != nil {
			request, err := model.Find[models.ApprovalRequest](ctx, *current.ApprovalRequestID)
			if err != nil {
				return err
			}

			return approvals.Resubmit(tx, &request, comment)
		}

		year, err := model.Find[models.AcademicYear](ctx, current.AcademicYearID)
		if err != nil {
			return err
		}
		link := "/staff/money/fee-structures/" + strconv.FormatInt(current.ID, 10)
		_, err = approvals.Submit(tx, approvals.Submission{
			SubjectType: models.FeeStructureSubject,
			SubjectID:   current.ID,
			Title:       fmt.Sprintf("%s fee structure, %s", current.Name, year.Name),
			Link:        &link,
			Chain:       Chain(),
		}, comment)

		return err
	})
}

// Problems lists what stops a structure being submitted: no items or
// programmes, instalments that don't add up to 100%, an item limited to
// programmes the structure doesn't cover, or a programme level another
// structure of the same year already prices.
func Problems(ctx context.Context, structure models.FeeStructure) ([]Problem, error) {
	if err := model.Load(ctx, &structure, "items", "instalments", "coverages.programme"); err != nil {
		return nil, err
	}

	var problems []Problem
	if len(structure.Items) == 0 {
		problems = append(problems, Problem{"items", "Add at least one fee item."})
	}

	covered := map[int64]bool{}
	for _, c := range structure.Coverages {
		covered[c.ProgrammeID] = true
	}
	for _, item := range structure.Items {
		for _, id := range item.OnlyProgrammeIDs.V {
			if !covered[id] {
				problems = append(problems, Problem{"items", fmt.Sprintf("%s is limited to a programme this structure doesn't cover.", item.Name)})
				break
			}
		}
	}

	var share int
	for _, i := range structure.Instalments {
		share += int(i.Share)
	}
	switch {
	case len(structure.Instalments) == 0:
		problems = append(problems, Problem{"instalments", "Add at least one instalment."})
	case share != 100:
		problems = append(problems, Problem{"instalments", fmt.Sprintf("Instalment shares add up to %d%%. They must add up to 100%%.", share)})
	}

	if len(structure.Coverages) == 0 {
		return append(problems, Problem{"coverage", "Choose the programmes and levels this structure applies to."}), nil
	}

	overlaps, err := Overlaps(ctx, structure)
	if err != nil {
		return nil, err
	}

	return append(problems, overlaps...), nil
}

// Overlaps names the programme levels this structure shares with another
// structure of the same year: a student can only have one.
func Overlaps(ctx context.Context, structure models.FeeStructure) ([]Problem, error) {
	type clash struct {
		Programme string `db:"programme"`
		Level     int16  `db:"level"`
		Structure string `db:"structure"`
	}
	clashes, err := db.Select[clash](ctx, `
		select p.name as programme, mine.level, other.name as structure
		from fee_coverages mine
		join fee_coverages theirs on theirs.programme_id = mine.programme_id and theirs.level = mine.level
			and theirs.fee_structure_id <> mine.fee_structure_id
		join fee_structures other on other.id = theirs.fee_structure_id and other.academic_year_id = ?
		join programmes p on p.id = mine.programme_id
		where mine.fee_structure_id = ?
		order by p.name, mine.level`, structure.AcademicYearID, structure.ID)
	if err != nil {
		return nil, err
	}

	problems := make([]Problem, len(clashes))
	for i, c := range clashes {
		problems[i] = Problem{"coverage", fmt.Sprintf("%s L%d is also in “%s”. A student can only have one fee structure.", c.Programme, c.Level, c.Structure)}
	}

	return problems, nil
}

// CopyInto copies a structure's items, instalments and coverage into a new
// draft, raising every amount by a percentage and moving due dates by the
// years between the two academic years.
func CopyInto(ctx context.Context, from, to models.FeeStructure, raise int, years int) error {
	if err := model.Load(ctx, &from, "items", "instalments", "coverages"); err != nil {
		return err
	}
	for _, item := range from.Items {
		item.ID, item.FeeStructureID = 0, to.ID
		item.AmountNational = raised(item.AmountNational, raise)
		item.AmountCEMAC = raised(item.AmountCEMAC, raise)
		item.AmountInternational = raised(item.AmountInternational, raise)
		if err := model.Create(ctx, &item); err != nil {
			return err
		}
	}
	for _, instalment := range from.Instalments {
		instalment.ID, instalment.FeeStructureID = 0, to.ID
		instalment.DueOn = instalment.DueOn.AddYears(years)
		if err := model.Create(ctx, &instalment); err != nil {
			return err
		}
	}
	for _, coverage := range from.Coverages {
		coverage.ID, coverage.FeeStructureID = 0, to.ID
		if err := model.Create(ctx, &coverage); err != nil {
			return err
		}
	}

	return nil
}

// raised rounds a raised amount to the nearest 500 XAF, as fees are quoted.
func raised(amount int64, percent int) int64 {
	if percent == 0 {
		return amount
	}
	value := amount * int64(100+percent) / 100

	return (value + 250) / 500 * 500
}

// Visible is the structures the active role sees: every one university-wide,
// and a faculty's own within a faculty.
func Visible(r *web.Request) (*model.Builder[models.FeeStructure], error) {
	active, err := access.Active(r)
	if err != nil {
		return nil, err
	}

	return model.Query[models.FeeStructure]().Scope(access.Within[models.FeeStructure](active, access.Columns{
		models.ScopeFaculty: "faculty_id",
	})), nil
}
