// Package scholarships governs scholarship and waiver schemes: the Bursar
// drafts who qualifies and what comes off which fees within a budget, and
// the Vice-Chancellor approves the scheme before anyone is awarded.
package scholarships

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"unicode"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/approvals"
	"app/models"
)

// MayEdit allows changes while a scheme is a draft or returned, by
// university-wide finance approvers: the Bursar and their deputy.
func MayEdit(r *web.Request, scheme models.ScholarshipScheme) error {
	if err := auth.Authorize(r, access.CanUniversityWide(r, models.Finance, models.Approve)); err != nil {
		return err
	}
	if !scheme.Editable() {
		return auth.Deny("This scheme is with the Vice-Chancellor or approved, so it can't change.")
	}

	return nil
}

// Change applies an edit while holding the scheme's row, so an edit and a
// submit can't interleave.
func Change(r *web.Request, scheme models.ScholarshipScheme, edit func(tx *web.Request, current models.ScholarshipScheme) error) error {
	return db.Transaction(r, func(ctx context.Context) error {
		tx := r.WithContext(ctx)
		current, err := model.Query[models.ScholarshipScheme]().WhereEq("id", scheme.ID).LockForUpdate().Sole(ctx)
		if err != nil {
			return err
		}
		if err := MayEdit(tx, current); err != nil {
			return err
		}

		return edit(tx, current)
	})
}

// Chain is who approves a scheme: the Vice-Chancellor.
func Chain() []models.ApprovalStep {
	return []models.ApprovalStep{
		{Label: "Vice-Chancellor", RoleKey: "vice_chancellor", ScopeType: models.ScopeUniversity},
	}
}

// Submit sends a draft to the Vice-Chancellor, or a returned scheme back.
func Submit(r *web.Request, scheme models.ScholarshipScheme, comment *string) error {
	return Change(r, scheme, func(tx *web.Request, current models.ScholarshipScheme) error {
		if current.Status == models.SchemeReturned && current.ApprovalRequestID != nil {
			request, err := model.Find[models.ApprovalRequest](tx, *current.ApprovalRequestID)
			if err != nil {
				return err
			}

			return approvals.Resubmit(tx, &request, comment)
		}

		year, err := model.Find[models.AcademicYear](tx, current.AcademicYearID)
		if err != nil {
			return err
		}
		link := Link(current)
		_, err = approvals.Submit(tx, approvals.Submission{
			SubjectType: models.SchemeSubject,
			SubjectID:   current.ID,
			Title:       fmt.Sprintf("%s scholarship scheme, %s", current.Name, year.Name),
			Link:        &link,
			Chain:       Chain(),
		}, comment)

		return err
	})
}

// Code is a short code for a scheme from the initials of its name, such as
// VCM for the Vice-Chancellor's Merit Award, numbered when the year already
// has one.
func Code(ctx context.Context, yearID int64, name string) (string, error) {
	var initials strings.Builder
	for _, word := range strings.FieldsFunc(name, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '\'' }) {
		if initials.Len() == 3 {
			break
		}
		initials.WriteRune(unicode.ToUpper([]rune(word)[0]))
	}
	base := initials.String()
	if base == "" {
		base = "SCH"
	}

	code := base
	for n := 2; ; n++ {
		taken, err := model.Query[models.ScholarshipScheme]().WhereEq("academic_year_id", yearID).WhereEq("code", code).Exists(ctx)
		if err != nil || !taken {
			return code, err
		}
		code = base + strconv.Itoa(n)
	}
}

func Link(scheme models.ScholarshipScheme) string {
	return "/staff/money/scholarships/" + strconv.FormatInt(scheme.ID, 10)
}

// Find is the scheme a request's {scheme} path names.
func Find(r *web.Request) (models.ScholarshipScheme, error) {
	id, err := strconv.ParseInt(r.PathValue("scheme"), 10, 64)
	if err != nil {
		return models.ScholarshipScheme{}, &web.Error{Status: http.StatusNotFound}
	}

	return model.Query[models.ScholarshipScheme]().WhereEq("id", id).Sole(r)
}
