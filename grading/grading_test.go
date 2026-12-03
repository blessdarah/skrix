package grading

import (
	"testing"

	"go.laravel.com/numeric"
)

func TestTheDefaultScaleCoversEveryMark(t *testing.T) {
	if problems := Problems(DefaultBands()); len(problems) != 0 {
		t.Fatalf("default scale problems: %v", problems)
	}

	for mark, want := range map[int16]string{0: "F", 39: "F", 40: "D", 49: "D+", 50: "C", 54: "C", 79: "B+", 80: "A", 100: "A"} {
		if band, ok := Band(DefaultBands(), mark); !ok || band.Letter != want {
			t.Errorf("Band(%d) = %q, want %s", mark, band.Letter, want)
		}
	}
}

func TestProblemsFindGapsOverlapsAndInversions(t *testing.T) {
	bands := DefaultBands()
	bands[0].MinMark = 82                       // A now starts at 82: 80–81 uncovered
	bands[4].MaxMark = 56                       // C overlaps C+
	bands[1].Points = numeric.MustParse("4.50") // B+ above A
	bands[7].Letter = "D"                       // duplicate letter

	got := Problems(bands)
	if len(got) != 4 {
		t.Fatalf("want 4 problems, got %d: %v", len(got), got)
	}
}

func TestGPAIsCreditWeighted(t *testing.T) {
	got := GPA([]Result{
		{Credits: 6, Points: numeric.MustParse("4.00")},
		{Credits: 3, Points: numeric.MustParse("2.00")},
		{Credits: 3, Points: numeric.MustParse("0.00")},
	})
	if got.String() != "2.50" {
		t.Errorf("GPA = %s, want 2.50", got)
	}

	rounded := GPA([]Result{{Credits: 3, Points: numeric.MustParse("4.00")}, {Credits: 4, Points: numeric.MustParse("3.50")}})
	if rounded.String() != "3.71" {
		t.Errorf("GPA of 26/7 = %s, want 3.71", rounded)
	}

	if zero := GPA(nil); zero.String() != "0.00" {
		t.Errorf("GPA of nothing = %s, want 0.00", zero)
	}
}
