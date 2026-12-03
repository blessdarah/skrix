// Package grading turns marks into letters and grade points, and grade
// points into a GPA, using the institution's grade scale.
package grading

import (
	"fmt"
	"slices"

	"go.laravel.com/numeric"

	"app/models"
)

// DefaultBands is the scale used until the institution sets its own: a pass
// at C (50), with D+ and D only passing through compensation.
func DefaultBands() []models.GradeBand {
	band := func(letter string, lo, hi int16, points string, passing bool) models.GradeBand {
		return models.GradeBand{Letter: letter, MinMark: lo, MaxMark: hi, Points: numeric.MustParse(points), Passing: passing}
	}

	return []models.GradeBand{
		band("A", 80, 100, "4.00", true),
		band("B+", 70, 79, "3.50", true),
		band("B", 60, 69, "3.00", true),
		band("C+", 55, 59, "2.50", true),
		band("C", 50, 54, "2.00", true),
		band("D+", 45, 49, "1.50", false),
		band("D", 40, 44, "1.00", false),
		band("F", 0, 39, "0.00", false),
	}
}

// Problems checks that a scale gives every whole mark from 0 to 100 exactly
// one letter, and that a higher mark never earns fewer points.
func Problems(bands []models.GradeBand) []string {
	if len(bands) == 0 {
		return []string{"The grade scale needs at least one band."}
	}

	sorted := slices.Clone(bands)
	slices.SortFunc(sorted, func(a, b models.GradeBand) int { return int(a.MinMark) - int(b.MinMark) })

	var problems []string
	letters := map[string]bool{}
	next := int16(0)
	for i, b := range sorted {
		if letters[b.Letter] {
			problems = append(problems, fmt.Sprintf("%s appears more than once.", b.Letter))
		}
		letters[b.Letter] = true

		if b.MinMark > b.MaxMark {
			problems = append(problems, fmt.Sprintf("%s starts above where it ends.", b.Letter))
		}
		if b.MinMark > next {
			problems = append(problems, fmt.Sprintf("No letter covers marks %d to %d.", next, b.MinMark-1))
		}
		if b.MinMark < next {
			problems = append(problems, fmt.Sprintf("%s overlaps the band below it.", b.Letter))
		}
		if i > 0 && b.Points.Cmp(sorted[i-1].Points) < 0 {
			problems = append(problems, fmt.Sprintf("%s earns fewer points than the band below it.", b.Letter))
		}
		next = b.MaxMark + 1
	}
	if next <= 100 {
		problems = append(problems, fmt.Sprintf("No letter covers marks %d to 100.", next))
	}

	return problems
}

// Band finds the letter a whole mark out of 100 earns.
func Band(bands []models.GradeBand, mark int16) (models.GradeBand, bool) {
	for _, b := range bands {
		if mark >= b.MinMark && mark <= b.MaxMark {
			return b, true
		}
	}

	return models.GradeBand{}, false
}

// Result is one course's contribution to a GPA.
type Result struct {
	Credits int16
	Points  numeric.Decimal
}

// GPA is the credit-weighted mean of the results' grade points, to two
// decimal places. No credits give a GPA of zero.
func GPA(results []Result) numeric.Decimal {
	total := numeric.FromInt(0)
	credits := int64(0)
	for _, r := range results {
		total = total.Add(r.Points.Mul(numeric.FromInt(int64(r.Credits))))
		credits += int64(r.Credits)
	}
	if credits == 0 {
		return numeric.MustParse("0.00")
	}

	return total.Div(numeric.FromInt(credits), 2)
}
