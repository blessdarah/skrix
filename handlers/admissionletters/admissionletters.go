// Package admissionletters is the decision letters for an approved
// admission list: admissions preview each kind in either language, then send
// them to every applicant on the list.
package admissionletters

import (
	"slices"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/admissions"
	"app/models"
)

type Filter struct {
	Kind        models.LetterKind `json:"kind"`
	Application int64             `json:"application"`
	Locale      string            `json:"locale"`
}

// Applicant is one name in the "Preview as" list.
type Applicant struct {
	ID     int64   `json:"id"`
	Name   string  `json:"name"`
	Number *string `json:"number"`
	Locale string  `json:"locale"`
}

// Reach is how many applicants on the list each channel reaches.
type Reach struct {
	Portal  int `json:"portal" db:"portal"`
	Email   int `json:"email" db:"email"`
	SMS     int `json:"sms" db:"sms"`
	NoEmail int `json:"no_email" db:"no_email"`
}

// Sent sums up the letters already sent for the list.
type Sent struct {
	Letters int        `json:"letters" db:"letters"`
	Emailed int        `json:"emailed" db:"emailed"`
	Texted  int        `json:"texted" db:"texted"`
	SentAt  *time.Time `json:"sent_at" db:"sent_at"`
}

var kinds = []models.LetterKind{models.LetterOffer, models.LetterWaitlist, models.LetterNotAdmitted}

var statusOf = map[models.LetterKind]models.ApplicationStatus{
	models.LetterOffer:       models.ApplicationAdmitted,
	models.LetterWaitlist:    models.ApplicationWaitlisted,
	models.LetterNotAdmitted: models.ApplicationNotAdmitted,
}

const previewable = 200

// Index previews a letter as one applicant would get it, with what sending
// would reach.
func Index(r *web.Request) *web.Response {
	list, err := admissions.ApprovedList(r)
	if err != nil {
		return web.Fail(err)
	}
	filter, err := r.Query[Filter]()
	if err != nil {
		return web.Fail(err)
	}
	if !slices.Contains(kinds, filter.Kind) {
		filter.Kind = kinds[0]
	}

	counts := map[models.LetterKind]int{}
	for _, kind := range kinds {
		if counts[kind], err = onList(list).WhereEq("status", statusOf[kind]).Count(r); err != nil {
			return web.Fail(err)
		}
	}
	applications, err := onList(list).With("user").WhereEq("status", statusOf[filter.Kind]).OrderBy("id").Limit(previewable).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	applicants := make([]Applicant, 0, len(applications))
	for _, a := range applications {
		applicant := Applicant{ID: a.ID, Number: a.Number}
		if a.User != nil {
			applicant.Name, applicant.Locale = a.User.Name, a.User.Locale
		}
		applicants = append(applicants, applicant)
	}

	props := inertia.Props{"list": list, "filter": filter, "counts": counts, "applicants": applicants, "preview": nil}
	if i := slices.IndexFunc(applications, func(a models.Application) bool { return a.ID == filter.Application }); i >= 0 || len(applications) > 0 {
		shown := applications[max(i, 0)]
		filter.Application = shown.ID
		if err := model.Load(r, &shown, "decision_programme"); err != nil {
			return web.Fail(err)
		}
		letter, err := admissions.LetterFor(r, list, shown, filter.Locale)
		if err != nil {
			return web.Fail(err)
		}
		filter.Locale = letter.Locale
		if record, err := model.Query[models.DecisionLetter]().WhereEq("application_id", shown.ID).First(r); err == nil {
			letter.Reference, letter.Date = record.Reference, record.SentAt
		} else if !db.IsNotFound(err) {
			return web.Fail(err)
		}
		props["preview"], props["filter"] = letter.Content(), filter
	}

	reach, err := db.Select[Reach](r, `
		select count(*) as portal,
			count(*) filter (where u.email <> '') as email,
			count(*) filter (where coalesce(u.phone, '') <> '') as sms,
			count(*) filter (where u.email = '') as no_email
		from applications a join users u on u.id = a.user_id
		where a.admission_list_id = ? and a.status in (?, ?, ?)`, append([]any{list.ID}, admissions.Outcomes...)...)
	if err != nil {
		return web.Fail(err)
	}
	sent, err := db.Select[Sent](r, `
		select count(*) as letters, count(*) filter (where emailed) as emailed, count(*) filter (where texted) as texted, max(sent_at) as sent_at
		from decision_letters where admission_list_id = ?`, list.ID)
	if err != nil {
		return web.Fail(err)
	}
	waiting, err := onList(list).WhereRaw("not exists (select 1 from decision_letters dl where dl.application_id = applications.id)").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	props["reach"], props["sent"], props["waiting"] = reach[0], sent[0], waiting

	return inertia.Render("Students/DecisionLetters", props)
}

type Form struct {
	Email bool `json:"email"`
	SMS   bool `json:"sms"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f)
}

// Store sends the letters every applicant on the list is still waiting for.
func Store(r *web.Request) *web.Response {
	list, err := admissions.ApprovedList(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := admissions.SendLetters(r, list, form.Email, form.SMS); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "letters.sent")

	return web.Redirect(admissions.ListLink(list) + "/letters")
}

func onList(list models.AdmissionList) *model.Builder[models.Application] {
	return model.Query[models.Application]().WhereEq("admission_list_id", list.ID).WhereIn("status", admissions.Outcomes)
}
