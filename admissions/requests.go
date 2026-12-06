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
	"app/uploads"
)

// ReplyDays is how many working days admissions has to answer a request,
// counted again each time the applicant writes back.
const ReplyDays = 2

// VisibleRequests limits a help request query to the active role's reach,
// by the programmes the application chose.
func VisibleRequests(r *web.Request) (func(*model.Builder[models.HelpRequest]) *model.Builder[models.HelpRequest], error) {
	where, args, err := reach(r, "application_choices c join programmes p on p.id = c.programme_id", "c.application_id = help_requests.application_id")
	if err != nil {
		return nil, err
	}

	return func(q *model.Builder[models.HelpRequest]) *model.Builder[models.HelpRequest] {
		if where == "" {
			return q
		}

		return q.WhereRaw(where, args...)
	}, nil
}

// WorkingDaysAfter is the day n working days after from, skipping weekends.
func WorkingDaysAfter(from date.Date, n int) date.Date {
	day := from
	for n > 0 {
		day = day.AddDays(1)
		if wd := day.Weekday(); wd != time.Saturday && wd != time.Sunday {
			n--
		}
	}

	return day
}

// NewRequest is what an applicant sends: a question, or for a correction
// the field and the value it should have.
type NewRequest struct {
	Kind           models.HelpKind
	Subject        string
	Field          string
	RequestedValue string
	Body           string
	FileID         *int64
}

// OpenRequest records the applicant's request about their application with
// its first message, numbers it, and texts them the tracking number.
func OpenRequest(r *web.Request, application models.Application, sent NewRequest) (models.HelpRequest, error) {
	user := models.CurrentUser(r)
	request := models.HelpRequest{
		UserID: user.ID, ApplicationID: application.ID, Kind: sent.Kind, Subject: strings.TrimSpace(sent.Subject),
		ReplyBy: WorkingDaysAfter(date.Today(r), ReplyDays),
	}
	if sent.Kind == models.HelpCorrection {
		current := user.Name
		if sent.Field == "date_of_birth" {
			current = ""
			if application.DateOfBirth != nil {
				current = application.DateOfBirth.String()
			}
		}
		requested := strings.TrimSpace(sent.RequestedValue)
		if requested == current {
			return request, invalid("requested_value", "This is what your record already says.")
		}
		request.Field, request.CurrentValue, request.RequestedValue = &sent.Field, &current, &requested
	}
	err := db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &request); err != nil {
			return err
		}
		number := fmt.Sprintf("HLP-%d-%05d", date.Today(ctx).Year, request.ID)
		if err := model.Update(ctx, &request, db.Values{"number": number}); err != nil {
			return err
		}
		if err := addMessage(ctx, request.ID, user.ID, false, sent.Body, sent.FileID, nil); err != nil {
			return err
		}
		if err := audit.Record(r.WithContext(ctx), audit.Entry{
			Action: "help_request.sent", Subject: &audit.Subject{Type: models.HelpRequestSubject, ID: request.ID}, After: request,
		}); err != nil {
			return err
		}

		return notifyRequest(ctx, request, user, models.HelpNew)
	})

	return request, err
}

// ReplyToRequest adds the applicant's message to their open request. An
// answer to a question from admissions restarts admissions' reply clock.
func ReplyToRequest(r *web.Request, request models.HelpRequest, body string, fileID *int64) error {
	return db.Transaction(r, func(ctx context.Context) error {
		current, err := model.Query[models.HelpRequest]().WhereEq("id", request.ID).LockForUpdate().Sole(ctx)
		if err != nil {
			return err
		}
		if current.Status == models.HelpResolved {
			return auth.Deny("This request is resolved. Send a new request if you still need help.")
		}
		values := db.Values{"reply_by": WorkingDaysAfter(date.Today(ctx), ReplyDays)}
		var event *models.HelpStatus
		if current.Status == models.HelpNeedsInfo {
			replied := models.HelpReplied
			event = &replied
			values["status"], values["info_due_on"] = replied, nil
		}
		if err := model.Update(ctx, &current, values); err != nil {
			return err
		}
		if err := addMessage(ctx, current.ID, current.UserID, false, body, fileID, event); err != nil {
			return err
		}

		return audit.Record(r.WithContext(ctx), audit.Entry{
			Action: "help_request.replied", Subject: &audit.Subject{Type: models.HelpRequestSubject, ID: current.ID},
			After: map[string]any{"status": current.Status},
		})
	})
}

// Answer is what admissions adds to a request: a message to the applicant
// or a staff-only note, and optionally a new status. Asking for more
// information needs the day the applicant should reply by.
type Answer struct {
	Body      string
	Internal  bool
	Status    models.HelpStatus
	InfoDueOn *date.Date
	FileID    *int64
}

// AnswerRequest adds admissions' message or note and moves the request on.
// Whoever answers a request nobody holds picks it up. The applicant hears
// about every message and status change meant for them.
func AnswerRequest(r *web.Request, request models.HelpRequest, answer Answer) error {
	body := strings.TrimSpace(answer.Body)
	switch answer.Status {
	case "", models.HelpInReview:
	case models.HelpNeedsInfo, models.HelpResolved:
		if answer.Internal {
			return invalid("status", "Tell the applicant why: switch to a reply to change this status.")
		}
		if body == "" {
			return invalid("body", "Write to the applicant to explain.")
		}
	default:
		return invalid("status", "Choose a status admissions can set.")
	}
	if answer.Status == models.HelpNeedsInfo && (answer.InfoDueOn == nil || !answer.InfoDueOn.After(date.Today(r))) {
		return invalid("info_due_on", "Choose a day after today for the applicant to reply by.")
	}
	if body == "" && answer.FileID == nil && answer.Status == "" {
		return invalid("body", "Write a message.")
	}
	staff := models.CurrentUser(r)

	return db.Transaction(r, func(ctx context.Context) error {
		current, err := model.Query[models.HelpRequest]().With("user").WhereEq("id", request.ID).LockForUpdate().Sole(ctx)
		if err != nil {
			return err
		}
		if current.Status == models.HelpResolved {
			return auth.Deny("This request is resolved and can't change.")
		}
		if current.Status == models.HelpAwaiting && answer.Status != "" {
			return auth.Deny("This correction is waiting for the Registrar. Its status changes once they decide.")
		}
		before := current
		values := db.Values{}
		if current.AssignedToID == nil {
			values["assigned_to_id"] = staff.ID
		}
		next := answer.Status
		if next == "" && !answer.Internal && (current.Status == models.HelpNew || current.Status == models.HelpReplied) {
			next = models.HelpInReview
		}
		var event *models.HelpStatus
		if next != "" && next != current.Status {
			event = &next
			values["status"], values["info_due_on"] = next, nil
			switch next {
			case models.HelpNeedsInfo:
				values["info_due_on"] = *answer.InfoDueOn
			case models.HelpResolved:
				values["resolved_at"] = date.Now(ctx)
			}
		}
		if len(values) > 0 {
			if err := model.Update(ctx, &current, values); err != nil {
				return err
			}
		}
		if body != "" || answer.FileID != nil || event != nil {
			if err := addMessage(ctx, current.ID, staff.ID, answer.Internal, body, answer.FileID, event); err != nil {
				return err
			}
		}
		action := "help_request.answered"
		if answer.Internal {
			action = "help_request.noted"
		}
		if err := audit.Record(r.WithContext(ctx), audit.Entry{
			Action: action, Subject: &audit.Subject{Type: models.HelpRequestSubject, ID: current.ID},
			Before: map[string]any{"status": before.Status, "assigned_to_id": before.AssignedToID},
			After:  map[string]any{"status": current.Status, "assigned_to_id": current.AssignedToID, "info_due_on": current.InfoDueOn},
		}); err != nil {
			return err
		}
		if answer.Internal || (body == "" && answer.FileID == nil && (event == nil || *event == models.HelpInReview)) {
			return nil
		}

		return notifyRequest(ctx, current, current.User, current.Status)
	})
}

func addMessage(ctx context.Context, requestID, authorID int64, internal bool, body string, fileID *int64, event *models.HelpStatus) error {
	message := models.HelpMessage{HelpRequestID: requestID, AuthorID: authorID, Internal: internal, StoredFileID: fileID, Event: event}
	if body = strings.TrimSpace(body); body != "" {
		message.Body = &body
	}

	return model.Create(ctx, &message)
}

func notifyRequest(ctx context.Context, request models.HelpRequest, user *models.User, status models.HelpStatus) error {
	institution, err := models.CurrentInstitution(ctx)
	if err != nil {
		return err
	}
	notice := RequestNotice{
		Institution: institution.Name, Status: status, Field: deref(request.Field), ReplyBy: request.ReplyBy, InfoDueOn: request.InfoDueOn,
		URL: urls.To(ctx, fmt.Sprintf("/apply/requests/%d", request.ID)),
	}
	if request.Number != nil {
		notice.Number = *request.Number
	}

	return notification.Queue(ctx, notice, user)
}

// RequestNotice tells an applicant where their request stands: received,
// answered, waiting on them, or resolved.
type RequestNotice struct {
	Institution string
	Number      string
	Status      models.HelpStatus
	Field       string
	ReplyBy     date.Date
	InfoDueOn   *date.Date
	URL         string
}

func (n RequestNotice) Messages(user *models.User) (notification.Messages, error) {
	fr := user.Locale == "fr"
	var subject, lead, button string
	if fr {
		button = "Voir ma demande"
		switch n.Status {
		case models.HelpNew:
			subject = "Demande " + n.Number + " reçue"
			lead = fmt.Sprintf("Nous avons reçu votre demande %s. Le service des admissions répondra avant le %s.", n.Number, n.ReplyBy.Format("02/01"))
		case models.HelpNeedsInfo:
			subject = "Demande " + n.Number + " · informations demandées"
			lead = fmt.Sprintf("Le service des admissions a besoin de plus d'informations pour votre demande %s.", n.Number)
			if n.InfoDueOn != nil {
				lead += fmt.Sprintf(" Répondez avant le %s.", n.InfoDueOn.Format("02/01"))
			}
		case models.HelpCorrected:
			subject = "Demande " + n.Number + " · dossier corrigé"
			lead = "Votre nom est corrigé dans votre dossier."
			if n.Field == "date_of_birth" {
				lead = "Votre date de naissance est corrigée dans votre dossier."
			}
			lead += " Apportez l'original de votre pièce justificative au service de la scolarité."
		case models.HelpResolved:
			subject = "Demande " + n.Number + " résolue"
			lead = fmt.Sprintf("Votre demande %s est résolue. Lisez la note du service des admissions.", n.Number)
		default:
			subject = "Demande " + n.Number + " · nouvelle réponse"
			lead = fmt.Sprintf("Le service des admissions a répondu à votre demande %s.", n.Number)
		}
	} else {
		button = "View my request"
		switch n.Status {
		case models.HelpNew:
			subject = "Request " + n.Number + " received"
			lead = fmt.Sprintf("We got your request %s. Admissions will reply by %s.", n.Number, n.ReplyBy.Format("Mon 2 Jan"))
		case models.HelpNeedsInfo:
			subject = "Request " + n.Number + " · more information needed"
			lead = fmt.Sprintf("Admissions needs more information for your request %s.", n.Number)
			if n.InfoDueOn != nil {
				lead += fmt.Sprintf(" Please reply by %s.", n.InfoDueOn.Format("Mon 2 Jan"))
			}
		case models.HelpCorrected:
			subject = "Request " + n.Number + " · record corrected"
			lead = "Your name is corrected on your record."
			if n.Field == "date_of_birth" {
				lead = "Your date of birth is corrected on your record."
			}
			lead += " Bring the original document to the Registry."
		case models.HelpResolved:
			subject = "Request " + n.Number + " resolved"
			lead = fmt.Sprintf("Your request %s is resolved. Read the note from admissions.", n.Number)
		default:
			subject = "Request " + n.Number + " · new reply"
			lead = fmt.Sprintf("Admissions replied to your request %s.", n.Number)
		}
	}
	subject = n.Institution + " · " + subject

	return notification.Messages{
		Mail: mail.Message{Subject: subject, View: "mails.help-request", Data: map[string]any{
			"Title": subject, "Lead": lead, "Button": button, "URL": n.URL,
		}},
		Channels: []any{sms.Text{Body: n.Institution + ": " + lead + " " + n.URL}},
	}, nil
}

// AsApplicantSees hides the approval step from the applicant: a correction
// waiting for the Registrar is still "in review" to them.
func AsApplicantSees(request *models.HelpRequest) {
	if request.Status == models.HelpAwaiting {
		request.Status = models.HelpInReview
	}
	request.CheckedByID, request.RecordNote, request.ApprovalRequestID = nil, nil, nil
}

// Message is one entry of a request's conversation as a page shows it.
type Message struct {
	ID        int64              `json:"id"`
	Author    string             `json:"author"`
	FromStaff bool               `json:"from_staff"`
	Internal  bool               `json:"internal"`
	Body      *string            `json:"body"`
	File      *Attachment        `json:"file"`
	Event     *models.HelpStatus `json:"event"`
	CreatedAt time.Time          `json:"created_at"`
}

type Attachment struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
	URL  string `json:"url"`
}

// Thread is a request's conversation, oldest first. Staff-only notes are
// left out unless withNotes, and the count of those left out is returned.
func Thread(ctx context.Context, request models.HelpRequest, withNotes bool) ([]Message, int, error) {
	messages, err := model.Query[models.HelpMessage]().With("author", "stored_file").
		WhereEq("help_request_id", request.ID).OrderBy("created_at").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, 0, err
	}
	thread := make([]Message, 0, len(messages))
	hidden := 0
	for _, m := range messages {
		if m.Internal && !withNotes {
			hidden++
			continue
		}
		message := Message{
			ID: m.ID, FromStaff: m.AuthorID != request.UserID, Internal: m.Internal,
			Body: m.Body, Event: m.Event, CreatedAt: m.CreatedAt,
		}
		if m.Author != nil {
			message.Author = m.Author.Name
		}
		if m.StoredFile != nil {
			url, err := uploads.SignedURL(ctx, *m.StoredFile)
			if err != nil {
				return nil, 0, err
			}
			message.File = &Attachment{Name: m.StoredFile.OriginalName, Size: m.StoredFile.Size, URL: url}
		}
		thread = append(thread, message)
	}

	return thread, hidden, nil
}
