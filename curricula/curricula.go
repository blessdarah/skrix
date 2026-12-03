// Package curricula governs a curriculum's life: drafted and checked by the
// department, submitted by its HOD, approved by the Dean and then Senate,
// and published by the Registrar, after which it never changes.
package curricula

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
	"app/audit"
	"app/models"
)

// IncompleteError says why a curriculum isn't ready to submit.
type IncompleteError struct {
	Problems []string
}

func (e *IncompleteError) Error() string {
	return "curricula: " + strings.Join(e.Problems, " ")
}

// Unit loads the programme a curriculum belongs to and the department that
// owns it.
func Unit(ctx context.Context, curriculum models.Curriculum) (models.Programme, models.Department, error) {
	programme, err := model.Find[models.Programme](ctx, curriculum.ProgrammeID)
	if err != nil {
		return programme, models.Department{}, err
	}
	department, err := model.Find[models.Department](ctx, programme.DepartmentID)

	return programme, department, err
}

// MayEdit allows changes to a curriculum's courses and credit limits while
// it is a draft or returned, by roles that reach its department.
func MayEdit(r *web.Request, curriculum models.Curriculum, department models.Department) error {
	if err := auth.Authorize(r, access.CanInDepartment(r, models.Foundation, models.Enter, department)); err != nil {
		return err
	}
	if !curriculum.Editable() {
		return auth.Deny("This curriculum is with its approvers or published, so it can't change. Start the next intake's curriculum instead.")
	}

	return nil
}

// Chain is who approves a department's curriculum after its HOD submits it:
// the Dean of the faculty, then Senate. Senate decides in its own meeting and
// the Registrar records the decision here.
func Chain(department models.Department) []models.ApprovalStep {
	return []models.ApprovalStep{
		{Label: "Dean", RoleKey: "dean", ScopeType: models.ScopeFaculty, ScopeID: &department.FacultyID},
		{Label: "Senate (recorded by the Registrar)", RoleKey: "registrar", ScopeType: models.ScopeUniversity},
	}
}

// Submit sends a draft to its approvers, or a returned curriculum back to
// them. Only the HOD of the owning department submits.
func Submit(r *web.Request, curriculum models.Curriculum, comment *string) error {
	programme, department, err := Unit(r, curriculum)
	if err != nil {
		return err
	}
	if err := isHead(r, department); err != nil {
		return err
	}

	// The row lock makes a double-clicked submit wait, then find the
	// curriculum no longer editable, rather than open a second request.
	return db.Transaction(r, func(ctx context.Context) error {
		tx := r.WithContext(ctx)
		current, err := model.Query[models.Curriculum]().WhereEq("id", curriculum.ID).LockForUpdate().Sole(ctx)
		if err != nil {
			return err
		}
		if err := MayEdit(tx, current, department); err != nil {
			return err
		}
		if problems, err := Problems(ctx, current); err != nil {
			return err
		} else if len(problems) > 0 {
			return &IncompleteError{Problems: problems}
		}

		if current.Status == models.CurriculumReturned && current.ApprovalRequestID != nil {
			request, err := model.Find[models.ApprovalRequest](ctx, *current.ApprovalRequestID)
			if err != nil {
				return err
			}

			return approvals.Resubmit(tx, &request, comment)
		}

		link := "/staff/academics/curricula/" + strconv.FormatInt(current.ID, 10)
		_, err = approvals.Submit(tx, approvals.Submission{
			SubjectType: models.CurriculumSubject,
			SubjectID:   current.ID,
			Title:       fmt.Sprintf("%s curriculum, %d intake", programme.Code, current.IntakeYear),
			Link:        &link,
			Chain:       Chain(department),
		}, comment)

		return err
	})
}

// Change applies an edit while holding the curriculum's row, so an edit and
// a submit can't interleave: whichever runs second sees the other's result,
// and nothing changes once the curriculum is with its approvers.
func Change(r *web.Request, curriculum models.Curriculum, department models.Department, edit func(tx *web.Request) error) error {
	return db.Transaction(r, func(ctx context.Context) error {
		tx := r.WithContext(ctx)
		current, err := model.Query[models.Curriculum]().WhereEq("id", curriculum.ID).LockForUpdate().Sole(ctx)
		if err != nil {
			return err
		}
		if err := MayEdit(tx, current, department); err != nil {
			return err
		}

		return edit(tx)
	})
}

func isHead(r *web.Request, department models.Department) error {
	active, err := access.Active(r)
	if err != nil {
		return err
	}
	if active == nil || active.Role == nil || active.Role.Key != "head_of_department" ||
		active.ScopeType != models.ScopeDepartment || active.ScopeID == nil || *active.ScopeID != department.ID {
		return auth.Deny("Only the department's Head submits its curricula.")
	}

	return nil
}

// Publish makes an approved curriculum the one its intake is judged by. The
// Registrar publishes, and can't be whoever drafted it.
func Publish(r *web.Request, curriculum *models.Curriculum) error {
	if err := auth.Authorize(r, access.CanUniversityWide(r, models.Foundation, models.Enter)); err != nil {
		return err
	}
	active, err := access.Active(r)
	if err != nil {
		return err
	}
	if err := auth.Authorize(r, access.MayPublish(access.Duties{EnteredByID: curriculum.CreatedByID}, active)); err != nil {
		return err
	}

	user := r.User[models.User]()
	before := *curriculum
	err = db.Transaction(r, func(ctx context.Context) error {
		current, err := model.Query[models.Curriculum]().WhereEq("id", curriculum.ID).LockForUpdate().Sole(ctx)
		if err != nil {
			return err
		}
		if current.Status != models.CurriculumApproved {
			return auth.Deny("Only an approved curriculum can be published.")
		}

		return model.Update(ctx, curriculum, db.Values{
			"status": models.CurriculumPublished, "published_at": date.Now(ctx), "published_by_id": user.ID,
		})
	})
	if err != nil {
		return err
	}

	return audit.Record(r, audit.Entry{Action: "curriculum.published", Subject: &audit.Subject{Type: "curriculum", ID: curriculum.ID}, Before: before, After: *curriculum})
}

// Offers reports whether a department may put a course in its curricula:
// its own courses, and other departments' courses they opened to everyone.
func Offers(department models.Department, course models.Course) bool {
	return course.DepartmentID == department.ID || course.Shared
}

// Problems lists what stops a curriculum being submitted: no courses, a
// course its owner no longer shares, or a semester whose courses can't meet
// its credit limits.
func Problems(ctx context.Context, curriculum models.Curriculum) ([]string, error) {
	entries, err := model.Query[models.CurriculumCourse]().With("course").WhereEq("curriculum_id", curriculum.ID).Get(ctx)
	if err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return []string{"Add at least one course before submitting."}, nil
	}
	_, department, err := Unit(ctx, curriculum)
	if err != nil {
		return nil, err
	}

	var problems []string
	for _, e := range entries {
		if e.Course != nil && !Offers(department, *e.Course) {
			problems = append(problems, fmt.Sprintf("%s belongs to another department, which doesn't share it.", e.Course.Code))
		}
	}

	terms, err := model.Query[models.CurriculumTerm]().WhereEq("curriculum_id", curriculum.ID).OrderBy("level").OrderBy("semester").Get(ctx)
	if err != nil {
		return nil, err
	}

	for _, term := range terms {
		core, all := Credits(entries, term.Level, term.Semester)
		if core > term.MaxCredits {
			problems = append(problems, fmt.Sprintf("Level %d semester %d: core courses carry %d credits, more than the maximum of %d.", term.Level, term.Semester, core, term.MaxCredits))
		}
		if all < term.MinCredits {
			problems = append(problems, fmt.Sprintf("Level %d semester %d: all its courses carry %d credits, fewer than the minimum of %d.", term.Level, term.Semester, all, term.MinCredits))
		}
	}

	return problems, nil
}

// Credits sums the credits of a level and semester: its core courses, and
// every course including electives.
func Credits(entries []models.CurriculumCourse, level, semester int16) (core, all int16) {
	for _, e := range entries {
		if e.Level != level || e.Semester != semester || e.Course == nil {
			continue
		}
		all += e.Course.Credits
		if e.Kind == models.CourseCore {
			core += e.Course.Credits
		}
	}

	return core, all
}

// CopyInto copies another curriculum's courses and credit limits into a new
// one, as the starting point for the next intake.
func CopyInto(ctx context.Context, from, to models.Curriculum) error {
	entries, err := model.Query[models.CurriculumCourse]().WhereEq("curriculum_id", from.ID).Get(ctx)
	if err != nil {
		return err
	}
	for _, e := range entries {
		e.ID, e.CurriculumID = 0, to.ID
		if err := model.Create(ctx, &e); err != nil {
			return err
		}
	}

	terms, err := model.Query[models.CurriculumTerm]().WhereEq("curriculum_id", from.ID).Get(ctx)
	if err != nil {
		return err
	}
	for _, term := range terms {
		term.ID, term.CurriculumID = 0, to.ID
		if err := model.Create(ctx, &term); err != nil {
			return err
		}
	}

	return nil
}
