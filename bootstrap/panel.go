package bootstrap

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/admissions"
	"app/calendar"
	"app/fees"
	"app/models"
)

type semesterProgress struct {
	Name  string `json:"name"`
	Week  int    `json:"week"`
	Weeks int    `json:"weeks"`
}

// academicsPanel feeds the Academics context panel: what each section holds,
// whose view the panel shows, and where the semester stands.
func academicsPanel(r *web.Request) (map[string]any, error) {
	departments, err := model.Query[models.Department]().Count(r)
	if err != nil {
		return nil, err
	}
	programmes, err := model.Query[models.Programme]().Count(r)
	if err != nil {
		return nil, err
	}
	courses, err := model.Query[models.Course]().Count(r)
	if err != nil {
		return nil, err
	}
	scope, err := scopeName(r)
	if err != nil {
		return nil, err
	}

	var semester *semesterProgress
	openWindows := 0
	year, err := calendar.Current(r)
	if err != nil {
		return nil, err
	}
	if year != nil {
		if semester, err = currentSemester(r, year.ID); err != nil {
			return nil, err
		}
		now := date.Now(r)
		if openWindows, err = model.Query[models.CalendarWindow]().
			WhereEq("academic_year_id", year.ID).
			Where("opens_at", "<=", now).
			Where("closes_at", ">", now).
			Count(r); err != nil {
			return nil, err
		}
	}

	return map[string]any{
		"counts":      map[string]int{"departments": departments, "programmes": programmes, "courses": courses},
		"scope":       scope,
		"semester":    semester,
		"openWindows": openWindows,
	}, nil
}

// moneyPanel feeds the Money context panel.
func moneyPanel(r *web.Request) (map[string]any, error) {
	visible, err := fees.Visible(r)
	if err != nil {
		return nil, err
	}
	structures, schemes, slips := 0, 0, 0
	year, err := calendar.Current(r)
	if err != nil {
		return nil, err
	}
	var semester *semesterProgress
	if year != nil {
		if structures, err = visible.WhereEq("academic_year_id", year.ID).Count(r); err != nil {
			return nil, err
		}
		canView, err := auth.Can(r, access.Can(r, models.Finance, models.View))
		if err != nil {
			return nil, err
		}
		if canView {
			if schemes, err = model.Query[models.ScholarshipScheme]().WhereEq("academic_year_id", year.ID).Count(r); err != nil {
				return nil, err
			}
			if slips, err = model.Query[models.BankSlip]().WhereEq("status", models.SlipPending).Count(r); err != nil {
				return nil, err
			}
		}
		if semester, err = currentSemester(r, year.ID); err != nil {
			return nil, err
		}
	}
	scope, err := scopeName(r)
	if err != nil {
		return nil, err
	}

	canEdit, err := auth.Can(r, access.CanUniversityWide(r, models.Finance, models.Approve))
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"counts":   map[string]int{"feeStructures": structures, "scholarships": schemes, "slips": slips},
		"scope":    scope,
		"semester": semester,
		"canEdit":  canEdit,
	}, nil
}

// studentsPanel feeds the Students context panel.
func studentsPanel(r *web.Request) (map[string]any, error) {
	intakes, reviews, offers, requests := 0, 0, 0, 0
	var semester *semesterProgress
	if admissions.MayView(r) == nil {
		visible, err := admissions.VisibleIntakes(r)
		if err != nil {
			return nil, err
		}
		if intakes, err = model.Query[models.AdmissionIntake]().Scope(visible).
			WhereIn("status", []any{models.IntakeDraft, models.IntakeOpen}).Count(r); err != nil {
			return nil, err
		}
		if reviews, err = admissions.ToReview(r); err != nil {
			return nil, err
		}
		visibleOffers, err := admissions.VisibleOffers(r)
		if err != nil {
			return nil, err
		}
		if offers, err = model.Query[models.Offer]().Scope(visibleOffers).WhereEq("status", models.OfferPending).Count(r); err != nil {
			return nil, err
		}
		visibleRequests, err := admissions.VisibleRequests(r)
		if err != nil {
			return nil, err
		}
		if requests, err = model.Query[models.HelpRequest]().Scope(visibleRequests).
			WhereIn("status", []any{models.HelpNew, models.HelpInReview, models.HelpReplied}).Count(r); err != nil {
			return nil, err
		}
	}
	year, err := calendar.Current(r)
	if err != nil {
		return nil, err
	}
	if year != nil {
		if semester, err = currentSemester(r, year.ID); err != nil {
			return nil, err
		}
	}
	scope, err := scopeName(r)
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"counts":    map[string]int{"intakes": intakes, "reviews": reviews, "offers": offers, "requests": requests},
		"scope":     scope,
		"semester":  semester,
		"canManage": admissions.MayManage(r) == nil,
	}, nil
}

// scopeName is the unit the active role sees, or nil for the whole
// university.
func scopeName(r *web.Request) (*string, error) {
	active, err := access.Active(r)
	if err != nil || active == nil || active.ScopeID == nil {
		return nil, err
	}

	var name string
	switch active.ScopeType {
	case models.ScopeFaculty:
		faculty, err := model.Find[models.Faculty](r, *active.ScopeID)
		name = faculty.Name
		err = ignoreMissing(err)
		if err != nil || name == "" {
			return nil, err
		}
	case models.ScopeDepartment:
		department, err := model.Find[models.Department](r, *active.ScopeID)
		name = department.Name
		err = ignoreMissing(err)
		if err != nil || name == "" {
			return nil, err
		}
	default:
		return nil, nil
	}

	return &name, nil
}

func ignoreMissing(err error) error {
	if db.IsNotFound(err) {
		return nil
	}

	return err
}

func currentSemester(r *web.Request, yearID int64) (*semesterProgress, error) {
	today := date.Today(r)
	semesters, err := model.Query[models.Semester]().WhereEq("academic_year_id", yearID).OrderBy("starts_on").Get(r)
	if err != nil {
		return nil, err
	}

	for _, s := range semesters {
		if today.Before(s.StartsOn) || today.After(s.EndsOn) {
			continue
		}
		weeks := (s.StartsOn.DaysUntil(s.EndsOn) + 7) / 7

		return &semesterProgress{Name: s.Name, Week: s.StartsOn.DaysUntil(today)/7 + 1, Weeks: weeks}, nil
	}

	return nil, nil
}
