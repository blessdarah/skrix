package admissions

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/notification"
	"go.laravel.com/sms"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
)

// WaitlistWindow is how long a place offered from the waiting list stays
// open. It is shorter than the main deadline so a place that frees up
// late still reaches someone in time.
const WaitlistWindow = 72 * time.Hour

// OnWaitlist is a programme's waiting list in an intake, in the order its
// places are offered: the earliest decided first. It keeps those who took
// a place from it, so everyone's rank stays put as the list moves.
func OnWaitlist(intakeID, programmeID int64) *model.Builder[models.Application] {
	return model.Query[models.Application]().WhereEq("admission_intake_id", intakeID).
		WhereEq("decision", models.DecisionWaitlisted).WhereEq("decision_programme_id", programmeID).
		WhereIn("status", []any{models.ApplicationWaitlisted, models.ApplicationAdmitted}).
		OrderBy("decided_at").OrderBy("id")
}

// NextOnWaitlist is the waiting list from the first applicant not offered a
// place yet.
func NextOnWaitlist(intakeID, programmeID int64) *model.Builder[models.Application] {
	return OnWaitlist(intakeID, programmeID).WhereEq("status", models.ApplicationWaitlisted).
		WhereRaw("not exists (select 1 from offers o where o.application_id = applications.id)")
}

// OfferWaitlist offers the programme's open places to the next applicants
// on its waiting list, in list order, each for WaitlistWindow. Staff choose
// how many, never who. It returns the offers made.
func OfferWaitlist(r *web.Request, intakeID, programmeID int64, count int) ([]models.Offer, error) {
	if count < 1 {
		return nil, invalid("count", "Offer at least one place.")
	}
	var made []models.Offer
	err := db.Transaction(r, func(ctx context.Context) error {
		if _, err := model.Query[models.IntakeProgramme]().WhereEq("admission_intake_id", intakeID).
			WhereEq("programme_id", programmeID).LockForUpdate().Sole(ctx); db.IsNotFound(err) {
			return invalid("programme", "This programme isn't offered in the intake.")
		} else if err != nil {
			return err
		}
		found, err := standings(ctx, intakeID, "ip.programme_id = ?", []any{programmeID})
		if err != nil || len(found) != 1 {
			return err
		}
		if open := found[0].Open; count > open {
			return invalid("count", fmt.Sprintf("Only %d places are open.", open))
		}
		next, err := NextOnWaitlist(intakeID, programmeID).With("user").Limit(count).LockForUpdate().Get(ctx)
		if err != nil {
			return err
		}
		if len(next) < count {
			return invalid("count", fmt.Sprintf("Only %d applicants are waiting for a place.", len(next)))
		}
		intake, err := model.Find[models.AdmissionIntake](ctx, intakeID)
		if err != nil {
			return err
		}
		programme, err := model.Find[models.Programme](ctx, programmeID)
		if err != nil {
			return err
		}
		institution, err := models.CurrentInstitution(ctx)
		if err != nil {
			return err
		}
		expires := date.Now(ctx).Add(WaitlistWindow)
		for _, application := range next {
			offer := models.Offer{ApplicationID: application.ID, ProgrammeID: programmeID, Kind: models.OfferWaitlist, ExpiresAt: expires}
			if err := model.Create(ctx, &offer); err != nil {
				return err
			}
			if err := audit.Record(r.WithContext(ctx), audit.Entry{
				Action:  "offer.waitlist_offered",
				Subject: &audit.Subject{Type: OfferSubject, ID: offer.ID},
				After:   map[string]any{"application_id": application.ID, "expires_at": expires},
			}); err != nil {
				return err
			}
			notice := WaitlistNotice{
				Institution: institution.Name, Programme: programme, Expires: expires, Amount: intake.AcceptanceFee,
				URL: urls.To(ctx, fmt.Sprintf("/apply/applications/%d/offer", application.ID)),
			}
			if application.Number != nil {
				notice.Reference = *application.Number
			}
			if err := notification.Queue(ctx, notice, application.User); err != nil {
				return err
			}
			made = append(made, offer)
		}

		return nil
	})

	return made, err
}

// WaitlistNotice tells an applicant on the waiting list that a place is
// theirs to take, by SMS and email in their language.
type WaitlistNotice struct {
	Institution string
	Programme   models.Programme
	Expires     time.Time
	Amount      int64
	Reference   string
	URL         string
}

func (n WaitlistNotice) Messages(user *models.User) (notification.Messages, error) {
	fr := user.Locale == "fr"
	programme := n.Programme.Name
	if fr && n.Programme.NameFr != nil {
		programme = *n.Programme.NameFr
	}
	var subject, lead, pay, button, text string
	if fr {
		by := n.Expires.Format("02/01 à 15h04")
		subject = n.Institution + " · Une place est à vous"
		lead = fmt.Sprintf("Bonne nouvelle de la liste d'attente : une place en %s est maintenant à vous.", programme)
		pay = fmt.Sprintf("Acceptez-la avant le %s, sinon elle passe à la personne suivante.", by)
		if n.Amount > 0 {
			pay = fmt.Sprintf("Acceptez et payez %d XAF avant le %s, sinon elle passe à la personne suivante.", n.Amount, by)
		}
		button = "Accepter ma place"
		text = fmt.Sprintf("%s : %s %s Réf. %s %s", n.Institution, lead, pay, n.Reference, n.URL)
	} else {
		by := n.Expires.Format("Mon 2 Jan, 15:04")
		subject = n.Institution + " · A place is now yours"
		lead = fmt.Sprintf("Good news from the waiting list: a place in %s is now yours.", programme)
		pay = fmt.Sprintf("Accept it by %s or it goes to the next person.", by)
		if n.Amount > 0 {
			pay = fmt.Sprintf("Accept and pay %d XAF by %s or it goes to the next person.", n.Amount, by)
		}
		button = "Accept my place"
		text = fmt.Sprintf("%s: %s %s Ref %s %s", n.Institution, lead, pay, n.Reference, n.URL)
	}

	return notification.Messages{
		Mail: mail.Message{Subject: subject, View: "mails.waitlist-offer", Data: map[string]any{
			"Title": subject, "Lead": lead, "Pay": pay, "Button": button, "URL": n.URL,
		}},
		Channels: []any{sms.Text{Body: text}},
	}, nil
}
