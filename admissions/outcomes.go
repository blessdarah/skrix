package admissions

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Outcome is a published decision as the applicant reads it. Decision fields
// stay off the application's JSON, so only this carries them to applicant
// pages, and only once the Dean has approved the list.
type Outcome struct {
	Status      models.ApplicationStatus `json:"status"`
	PublishedAt *time.Time               `json:"published_at"`
	Programme   *models.Programme        `json:"programme"`
	Rank        int16                    `json:"rank"`
	Note        string                   `json:"note"`
	Letter      *models.DecisionLetter   `json:"letter"`
	Offer       *models.Offer            `json:"offer"`
}

// OutcomeOf is the application's published decision. Applications without
// one are refused, so their decision page doesn't exist.
func OutcomeOf(ctx context.Context, application models.Application) (Outcome, error) {
	if !slices.Contains(Outcomes, any(application.Status)) || application.AdmissionListID == nil {
		return Outcome{}, auth.DenyAsNotFound()
	}
	list, err := model.Find[models.AdmissionList](ctx, *application.AdmissionListID)
	if err != nil {
		return Outcome{}, err
	}
	outcome := Outcome{Status: application.Status, PublishedAt: list.ApprovedAt}
	if application.Status == models.ApplicationNotAdmitted && application.DecisionNote != nil {
		outcome.Note = *application.DecisionNote
	}
	if application.DecisionProgrammeID != nil {
		programme, err := model.Query[models.Programme]().With("department.faculty").WhereEq("id", *application.DecisionProgrammeID).Sole(ctx)
		if err != nil {
			return Outcome{}, err
		}
		outcome.Programme = &programme
		for _, choice := range application.Choices {
			if choice.ProgrammeID == programme.ID {
				outcome.Rank = choice.Rank
			}
		}
	}
	letter, err := model.Query[models.DecisionLetter]().WhereEq("application_id", application.ID).First(ctx)
	if err == nil {
		outcome.Letter = &letter
	} else if !db.IsNotFound(err) {
		return Outcome{}, err
	}

	outcome.Offer, err = OfferOf(ctx, application.ID)
	if err != nil {
		return Outcome{}, err
	}

	return outcome, nil
}

// LetterIn is the letter an applicant was sent, laid out in either language
// so they can read the copy they need.
func LetterIn(ctx context.Context, application models.Application, record models.DecisionLetter, locale string) (Content, error) {
	letter, err := sentLetter(ctx, application, record, locale)
	if err != nil {
		return Content{}, err
	}

	return letter.Content(), nil
}

func sentLetter(ctx context.Context, application models.Application, record models.DecisionLetter, locale string) (Letter, error) {
	list, err := model.Query[models.AdmissionList]().With("intake.academic_year", "faculty").WhereEq("id", record.AdmissionListID).Sole(ctx)
	if err != nil {
		return Letter{}, err
	}
	if err := model.Load(ctx, &application, "user", "decision_programme"); err != nil {
		return Letter{}, err
	}
	letter, err := LetterFor(ctx, list, application, locale)
	if err != nil {
		return Letter{}, err
	}
	letter.Kind, letter.Reference, letter.Date = record.Kind, record.Reference, record.SentAt

	return letter, nil
}
