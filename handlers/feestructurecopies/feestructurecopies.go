// Package feestructurecopies starts a year's fee structures from the year
// before: each becomes a draft, with amounts raised by a percentage.
package feestructurecopies

import (
	"context"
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
	"app/fees"
	"app/models"
)

type Form struct {
	FromYearID int64 `json:"from_year_id"`
	ToYearID   int64 `json:"to_year_id"`
	Raise      int   `json:"raise"`
}

func (Form) Authorize(r *web.Request) error {
	return auth.Authorize(r, access.CanUniversityWide(r, models.Finance, models.Approve))
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.FromYearID, rule.Required, model.Exists[models.AcademicYear]()),
		rule.Field(&f.ToYearID, rule.Required, model.Exists[models.AcademicYear](), rule.Different(&f.FromYearID)),
		rule.Field(&f.Raise, rule.Between(0, 100)),
	)
}

// Store copies every structure of the earlier year whose code the later year
// doesn't use yet, and skips the rest.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	from, err := model.Find[models.AcademicYear](r, form.FromYearID)
	if err != nil {
		return web.Fail(err)
	}
	to, err := model.Find[models.AcademicYear](r, form.ToYearID)
	if err != nil {
		return web.Fail(err)
	}
	years := to.StartsOn.Year - from.StartsOn.Year

	sources, err := model.Query[models.FeeStructure]().WhereEq("academic_year_id", from.ID).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	user := r.User[models.User]()
	copied := 0
	err = db.Transaction(r, func(ctx context.Context) error {
		for _, source := range sources {
			taken, err := model.Query[models.FeeStructure]().WhereEq("academic_year_id", to.ID).WhereEq("code", source.Code).Exists(ctx)
			if err != nil {
				return err
			}
			if taken {
				continue
			}
			draft := models.FeeStructure{
				AcademicYearID: to.ID, FacultyID: source.FacultyID, Code: source.Code, Name: source.Name,
				Status: models.FeeStructureDraft, CopiedFromID: &source.ID, CreatedByID: user.ID,
				PenaltyAmount: source.PenaltyAmount, PenaltyKind: source.PenaltyKind,
				PenaltyAfterDays: source.PenaltyAfterDays, PenaltyPer: source.PenaltyPer,
				HoldGraceDays: source.HoldGraceDays, HoldMinBalance: source.HoldMinBalance, HoldBlocks: source.HoldBlocks,
			}
			if err := model.Create(ctx, &draft); err != nil {
				return err
			}
			if err := fees.CopyInto(ctx, source, draft, form.Raise, years); err != nil {
				return err
			}
			copied++
		}

		return nil
	})
	if err != nil {
		return web.Fail(err)
	}
	if err := audit.Record(r, audit.Entry{Action: "fee_structures.copied", After: map[string]any{
		"from_year_id": from.ID, "to_year_id": to.ID, "raise": form.Raise, "copied": copied,
	}}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "feeStructuresCopied")

	return web.Redirect("/staff/money/fee-structures?year=" + strconv.FormatInt(to.ID, 10))
}
