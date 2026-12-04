package admissions

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/auth"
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

// Letter is everything a decision letter says about one applicant.
type Letter struct {
	Kind        models.LetterKind `json:"kind"`
	Locale      string            `json:"locale"`
	Reference   string            `json:"reference"`
	Date        time.Time         `json:"date"`
	Institution string            `json:"institution"`
	Faculty     string            `json:"faculty"`
	Applicant   string            `json:"applicant"`
	Programme   string            `json:"programme"`
	Year        string            `json:"year"`
	Note        string            `json:"note"`
	Signer      string            `json:"signer"`
	SignedOn    time.Time         `json:"signed_on"`
	PortalURL   string            `json:"portal_url"`
}

// Segment is a run of a letter's text; Field marks a value merged in for
// the applicant, which the preview highlights.
type Segment struct {
	Text  string `json:"text"`
	Field bool   `json:"field"`
}

// Content is a letter laid out for reading: on the preview, in the email
// and on the applicant's portal.
type Content struct {
	Title      string      `json:"title"`
	Greeting   []Segment   `json:"greeting"`
	Paragraphs [][]Segment `json:"paragraphs"`
	Signer     string      `json:"signer"`
	SignerRole string      `json:"signer_role"`
	Reference  string      `json:"reference"`
	Date       string      `json:"date"`
	Subject    string      `json:"subject"`
}

// Content writes the letter in its language: English, or French.
func (l Letter) Content() Content {
	fr := l.Locale == "fr"
	pick := func(en, french string) string {
		if fr {
			return french
		}
		return en
	}
	field := func(text string) Segment { return Segment{Text: text, Field: true} }
	text := func(text string) Segment { return Segment{Text: text} }

	c := Content{
		Greeting:   []Segment{text(pick("Dear ", "Cher(e) ")), field(l.Applicant), text(",")},
		Signer:     l.Signer,
		SignerRole: pick("Dean, ", "Doyen, ") + l.Faculty + " · " + pick("approved ", "approuvé le ") + longDate(l.SignedOn, l.Locale),
		Reference:  l.Reference,
		Date:       longDate(l.Date, l.Locale),
	}
	switch l.Kind {
	case models.LetterOffer:
		c.Title = pick("Offer of admission · ", "Offre d'admission · ") + l.Year
		c.Paragraphs = [][]Segment{
			{text(pick("We are pleased to offer you a place on ", "Nous avons le plaisir de vous offrir une place en ")), field(l.Programme),
				text(pick(" in the ", " à la ")), field(l.Faculty), text(pick(" for the ", " pour l'année académique ")), field(l.Year),
				text(pick(" academic year.", "."))},
			{text(pick("To keep your place, accept this offer on the applicant portal, where you will also find the acceptance deadline and your first fee instalment.",
				"Pour garder votre place, acceptez cette offre sur le portail des candidats, où vous trouverez aussi la date limite d'acceptation et votre premier versement."))},
			{text(pick("Bring the originals of your documents to registration.", "Apportez les originaux de vos documents à l'inscription."))},
		}
	case models.LetterWaitlist:
		c.Title = pick("Waiting list · ", "Liste d'attente · ") + l.Year
		c.Paragraphs = [][]Segment{
			{text(pick("Thank you for applying to ", "Merci d'avoir postulé en ")), field(l.Programme), text(pick(" in the ", " à la ")), field(l.Faculty),
				text(pick(". Every place has been offered for now, and you are on the waiting list for ", ". Toutes les places ont été offertes pour l'instant, et vous êtes sur la liste d'attente pour ")),
				field(l.Year), text(".")},
			{text(pick("If a place becomes free, we will offer it to you on the applicant portal. Keep your contact details up to date so we can reach you.",
				"Si une place se libère, nous vous l'offrirons sur le portail des candidats. Tenez vos coordonnées à jour pour que nous puissions vous joindre."))},
		}
	default:
		c.Title = pick("Admission decision · ", "Décision d'admission · ") + l.Year
		c.Paragraphs = [][]Segment{
			{text(pick("Thank you for applying to ", "Merci d'avoir postulé en ")), field(l.Programme), text(pick(" in the ", " à la ")), field(l.Faculty),
				text(pick(". We regret that we cannot offer you a place for ", ". Nous regrettons de ne pas pouvoir vous offrir de place pour ")), field(l.Year), text(".")},
			{text(pick("Reason: ", "Motif : ")), field(l.Note)},
			{text(pick("You are welcome to apply again when the next intake opens.", "Vous pourrez postuler à nouveau à l'ouverture de la prochaine session."))},
		}
	}
	c.Subject = l.Institution + " · " + c.Title

	return c
}

// Text is the SMS that points the applicant to their letter.
func (l Letter) Text() string {
	if l.Locale == "fr" {
		return fmt.Sprintf("%s : la décision sur votre candidature %s est disponible. Lisez votre lettre sur %s", l.Institution, l.Year, l.PortalURL)
	}

	return fmt.Sprintf("%s: the decision on your %s application is ready. Read your letter at %s", l.Institution, l.Year, l.PortalURL)
}

// LetterNotice delivers a decision letter by email and SMS. The applicant
// also reads it on the portal, which needs no message.
type LetterNotice struct {
	Letter Letter
	Email  bool
	SMS    bool
	Test   bool
}

func (n LetterNotice) Messages(user *models.User) (notification.Messages, error) {
	content := n.Letter.Content()
	if n.Test {
		content.Subject = "[Test] " + content.Subject
	}
	var messages notification.Messages
	if n.Email {
		button := "Open the applicant portal"
		if n.Letter.Locale == "fr" {
			button = "Ouvrir le portail des candidats"
		}
		messages.Mail = mail.Message{Subject: content.Subject, View: "mails.decision-letter", Data: map[string]any{"Letter": content, "URL": n.Letter.PortalURL, "Button": button}}
	}
	if n.SMS {
		messages.Channels = append(messages.Channels, sms.Text{Body: n.Letter.Text()})
	}

	return messages, nil
}

// Outcomes is the published statuses that get a letter.
var Outcomes = []any{models.ApplicationAdmitted, models.ApplicationWaitlisted, models.ApplicationNotAdmitted}

// LetterFor is the letter an application on an approved list gets, in the
// applicant's language unless another is asked for.
func LetterFor(ctx context.Context, list models.AdmissionList, application models.Application, locale string) (Letter, error) {
	institution, err := models.CurrentInstitution(ctx)
	if err != nil {
		return Letter{}, err
	}
	if locale != "en" && locale != "fr" {
		locale = "en"
		if application.User != nil && application.User.Locale == "fr" {
			locale = "fr"
		}
	}
	letter := Letter{
		Kind: models.LetterKinds[application.Status], Locale: locale, Date: date.Now(ctx), Institution: institution.Name,
		PortalURL: urls.To(ctx, "/apply/applications/"+fmt.Sprint(application.ID)),
	}
	if application.User != nil {
		letter.Applicant = application.User.Name
	}
	if application.DecisionNote != nil {
		letter.Note = *application.DecisionNote
	}
	if application.DecisionProgramme != nil {
		letter.Programme = localName(application.DecisionProgramme.Name, application.DecisionProgramme.NameFr, locale)
	}
	if list.Faculty != nil {
		letter.Faculty = localName(list.Faculty.Name, list.Faculty.NameFr, locale)
	}
	if list.Intake != nil && list.Intake.AcademicYear != nil {
		letter.Year = list.Intake.AcademicYear.Name
	}
	if list.ApprovedAt != nil {
		letter.SignedOn = *list.ApprovedAt
	}
	if list.ApprovalRequestID != nil {
		approval, err := model.Query[models.ApprovalAction]().With("actor").WhereEq("approval_request_id", *list.ApprovalRequestID).
			WhereEq("action", "approved").OrderByDesc("at").First(ctx)
		if err != nil && !db.IsNotFound(err) {
			return letter, err
		}
		if approval.Actor != nil {
			letter.Signer = approval.Actor.Name
		}
	}

	return letter, nil
}

// ApprovedList is the route's admission list, for admissions staff to send
// its letters once the Dean has approved it.
func ApprovedList(r *web.Request) (models.AdmissionList, error) {
	list, err := FindList(r)
	if err != nil {
		return list, err
	}
	if err := MayManage(r); err != nil {
		return list, err
	}
	if list.Status != models.AdmissionListApproved {
		return list, auth.Deny("Letters go out once the Dean approves the list.")
	}

	return list, nil
}

// SendLetters writes the letter for every applicant on an approved list who
// hasn't had one, and sends each by email and SMS where asked and possible.
// It returns how many went out.
func SendLetters(r *web.Request, list models.AdmissionList, email, text bool) (int, error) {
	if list.Status != models.AdmissionListApproved {
		return 0, auth.Deny("Letters go out once the Dean approves the list.")
	}
	sent := 0
	err := db.Transaction(r, func(ctx context.Context) error {
		if _, err := model.Query[models.AdmissionList]().WhereEq("id", list.ID).LockForUpdate().Sole(ctx); err != nil {
			return err
		}
		numbered, err := model.Query[models.DecisionLetter]().WhereEq("admission_list_id", list.ID).Count(ctx)
		if err != nil {
			return err
		}
		applications, err := model.Query[models.Application]().With("user", "decision_programme").
			WhereEq("admission_list_id", list.ID).WhereIn("status", Outcomes).
			WhereRaw("not exists (select 1 from decision_letters dl where dl.application_id = applications.id)").
			OrderBy("id").Get(ctx)
		if err != nil {
			return err
		}
		if len(applications) == 0 {
			return auth.Deny("Every applicant on this list already has their letter.")
		}
		now := date.Now(ctx)
		by := models.CurrentUser(r).ID
		for _, application := range applications {
			letter, err := LetterFor(ctx, list, application, "")
			if err != nil {
				return err
			}
			numbered++
			letter.Reference = strings.ReplaceAll(list.Code, "-", "/") + fmt.Sprintf("/%04d", numbered)
			record := models.DecisionLetter{
				ApplicationID: application.ID, AdmissionListID: list.ID, Kind: letter.Kind, Locale: letter.Locale,
				Reference: letter.Reference, Emailed: email && application.User != nil && application.User.Email != "",
				Texted: text && application.User != nil && application.User.SMSNumber() != "", SentByID: by, SentAt: now,
			}
			if err := model.Create(ctx, &record); err != nil {
				return err
			}
			if application.User != nil && (record.Emailed || record.Texted) {
				if err := notification.Queue(ctx, LetterNotice{Letter: letter, Email: record.Emailed, SMS: record.Texted}, application.User); err != nil {
					return err
				}
			}
			sent++
		}

		return audit.Record(r.WithContext(ctx), audit.Entry{
			Action: "decision_letters.sent", Subject: &audit.Subject{Type: ListSubject, ID: list.ID},
			After: map[string]any{"letters": sent, "email": email, "sms": text},
		})
	})

	return sent, err
}

// SentLetter is the letter an applicant was sent, as they read it on the
// portal, or nil before their letter goes out.
func SentLetter(ctx context.Context, application models.Application) (*Content, error) {
	record, err := model.Query[models.DecisionLetter]().WhereEq("application_id", application.ID).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	list, err := model.Query[models.AdmissionList]().With("intake.academic_year", "faculty").WhereEq("id", record.AdmissionListID).Sole(ctx)
	if err != nil {
		return nil, err
	}
	if err := model.Load(ctx, &application, "user", "decision_programme"); err != nil {
		return nil, err
	}
	letter, err := LetterFor(ctx, list, application, record.Locale)
	if err != nil {
		return nil, err
	}
	letter.Kind, letter.Reference, letter.Date = record.Kind, record.Reference, record.SentAt
	content := letter.Content()

	return &content, nil
}

func localName(name string, fr *string, locale string) string {
	if locale == "fr" && fr != nil && *fr != "" {
		return *fr
	}

	return name
}

var frenchMonths = []string{"janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"}

func longDate(t time.Time, locale string) string {
	if t.IsZero() {
		return ""
	}
	if locale == "fr" {
		return fmt.Sprintf("%d %s %d", t.Day(), frenchMonths[t.Month()-1], t.Year())
	}

	return t.Format("2 January 2006")
}
