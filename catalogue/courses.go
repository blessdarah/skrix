// Package catalogue keeps the course bank consistent: prerequisites that
// never loop back on themselves, equivalences stored once, and spreadsheet
// imports that report every bad row.
package catalogue

import (
	"context"
	"errors"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Prerequisite is one required course; courses that share an alternative
// can stand in for each other.
type Prerequisite struct {
	CourseID    int64 `json:"course_id"`
	Alternative int16 `json:"alternative"`
}

var ErrPrerequisiteLoop = errors.New("catalogue: a course can't require itself, directly or through its prerequisites")

// Save creates or updates the course and replaces its prerequisites and
// equivalences, all in one transaction.
func Save(ctx context.Context, course *models.Course, prerequisites []Prerequisite, equivalents []int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if course.ID == 0 {
			if err := model.Create(ctx, course); err != nil {
				return err
			}
		} else if err := model.Save(ctx, course); err != nil {
			return err
		}

		if err := checkLoops(ctx, course.ID, prerequisites); err != nil {
			return err
		}

		if _, err := model.Query[models.CoursePrerequisite]().WhereEq("course_id", course.ID).Delete(ctx); err != nil {
			return err
		}
		for _, p := range prerequisites {
			alternative := max(p.Alternative, 1)
			row := models.CoursePrerequisite{CourseID: course.ID, RequiredCourseID: p.CourseID, Alternative: alternative}
			if err := model.Create(ctx, &row); err != nil {
				return err
			}
		}

		_, err := model.Query[models.CourseEquivalence]().
			WhereEq("course_id", course.ID).
			OrWhereEq("equivalent_id", course.ID).
			Delete(ctx)
		if err != nil {
			return err
		}
		for _, other := range compact(equivalents, course.ID) {
			pair := models.CourseEquivalence{CourseID: min(course.ID, other), EquivalentID: max(course.ID, other)}
			if err := model.Create(ctx, &pair); err != nil {
				return err
			}
		}

		return nil
	})
}

// Equivalents returns, for each of the courses, the courses it is
// equivalent to.
func Equivalents(ctx context.Context, courseIDs []int64) (map[int64][]int64, error) {
	pairs, err := model.Query[models.CourseEquivalence]().
		WhereGroup(func(q *model.Builder[models.CourseEquivalence]) *model.Builder[models.CourseEquivalence] {
			return q.WhereIn("course_id", courseIDs).OrWhereGroup(func(q *model.Builder[models.CourseEquivalence]) *model.Builder[models.CourseEquivalence] {
				return q.WhereIn("equivalent_id", courseIDs)
			})
		}).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	out := make(map[int64][]int64, len(courseIDs))
	for _, pair := range pairs {
		out[pair.CourseID] = append(out[pair.CourseID], pair.EquivalentID)
		out[pair.EquivalentID] = append(out[pair.EquivalentID], pair.CourseID)
	}

	return out, nil
}

// checkLoops refuses prerequisites that lead back to the course.
// prerequisiteLock is the key of a transaction-scoped advisory lock that
// serialises prerequisite changes, so two saves can't each pass the loop
// check against the old graph and together store a cycle.
const prerequisiteLock = 7_310_001

func checkLoops(ctx context.Context, courseID int64, prerequisites []Prerequisite) error {
	if _, err := db.Exec(ctx, "select pg_advisory_xact_lock($1)", prerequisiteLock); err != nil {
		return err
	}

	edges, err := model.Query[models.CoursePrerequisite]().WhereNe("course_id", courseID).Get(ctx)
	if err != nil {
		return err
	}

	requires := map[int64][]int64{}
	for _, edge := range edges {
		requires[edge.CourseID] = append(requires[edge.CourseID], edge.RequiredCourseID)
	}

	seen := map[int64]bool{}
	pending := make([]int64, 0, len(prerequisites))
	for _, p := range prerequisites {
		pending = append(pending, p.CourseID)
	}
	for len(pending) > 0 {
		next := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if next == courseID {
			return ErrPrerequisiteLoop
		}
		if seen[next] {
			continue
		}
		seen[next] = true
		pending = append(pending, requires[next]...)
	}

	return nil
}

func compact(ids []int64, without int64) []int64 {
	out := slices.DeleteFunc(slices.Clone(ids), func(id int64) bool { return id == without })
	slices.Sort(out)

	return slices.Compact(out)
}

// SaveDetails creates or updates a course without touching its
// prerequisites or equivalences, as an import does.
func SaveDetails(ctx context.Context, course *models.Course) error {
	if course.ID == 0 {
		return model.Create(ctx, course)
	}

	return model.Save(ctx, course)
}
