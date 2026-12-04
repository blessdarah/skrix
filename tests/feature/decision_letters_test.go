package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/notificationtest"
	"go.laravel.com/sms"

	"app/admissions"
	"app/models"
	"app/tests"
)

func TestAdmissionsSendEachApplicantTheirLetterOnceTheDeanApproves(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)
	f := takingApplications(t, client, 0)
	programme := f.onFile[0]
	faculty := facultyOf(t, client, programme)
	registrar, _ := staffWith(t, client, "registrar", models.ScopeUniversity, nil)
	dean, _ := staffWith(t, client, "dean", models.ScopeFaculty, &faculty)
	staff, asDean := client.ActingAs(&registrar), client.ActingAs(&dean)

	// The applicant's own application is admitted, in French, with a phone.
	now := time.Now()
	admit, err := model.Query[models.Application]().WhereEq("user_id", f.applicant.ID).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &admit, db.Values{"status": models.ApplicationInVetting, "submitted_at": now}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.ApplicationChoice{ApplicationID: admit.ID, Rank: 1, ProgrammeID: programme.ID}); err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &f.applicant, db.Values{"locale": "fr", "phone": "+237670000001"}); err != nil {
		t.Fatal(err)
	}
	wait, refuse := vetted(t, client, f, programme), vetted(t, client, f, programme)
	if _, err := model.Query[models.User]().WhereEq("id", refuse.UserID).Update(client.Context(), db.Values{"email": ""}); err != nil {
		t.Fatal(err)
	}

	staff.PostJSON(decisions, decide([]int64{admit.ID}, "shortlisted", nil, f.intake.ID)).AssertValid()
	staff.PostJSON(decisions, decide([]int64{wait.ID}, "waitlisted", nil, f.intake.ID)).AssertValid()
	staff.PostJSON(decisions, decide([]int64{refuse.ID}, "not_admitted", map[string]any{"note": "Below the entry rules."}, f.intake.ID)).AssertValid()
	closeIntake(t, client, f.intake)
	staff.PostJSON(lists, map[string]any{"intake": f.intake.ID, "faculty_id": faculty}).AssertValid()
	list, err := model.Query[models.AdmissionList]().WhereEq("faculty_id", faculty).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := lists + "/" + itoa(list.ID)
	staff.Get(path + "/letters").AssertForbidden()
	asDean.PostJSON(path+"/approval", nil).AssertRedirect(path)
	asDean.Get(path + "/letters").AssertForbidden()

	staff.Get(path+"/letters").AssertInertia("Students/DecisionLetters").
		AssertProp("counts.offer", float64(1)).AssertProp("counts.waitlist", float64(1)).AssertProp("counts.not_admitted", float64(1)).
		AssertProp("filter.application", float64(admit.ID)).AssertProp("filter.locale", "fr").
		AssertProp("reach.portal", float64(3)).AssertProp("reach.email", float64(2)).AssertProp("reach.sms", float64(1)).
		AssertProp("reach.no_email", float64(1)).AssertProp("waiting", float64(3)).AssertProp("preview.signer", dean.Name)
	refusal := staff.Get(path + "/letters?kind=not_admitted&locale=en").Prop[admissions.Content]("preview")
	if !strings.HasPrefix(refusal.Title, "Admission decision") || refusal.Paragraphs[1][1].Text != "Below the entry rules." {
		t.Fatalf("not admitted letter = %+v, want the English refusal with its reason", refusal)
	}

	staff.PostJSON(path+"/letter-tests", map[string]any{"application": refuse.ID, "locale": "fr"}).AssertValid().AssertFlash("status", "letters.test")
	sent.AssertSentTo(&registrar, func(s notificationtest.Sent[admissions.LetterNotice]) bool {
		return s.Notification.Test && s.Mail != nil && strings.Contains(s.Mail.Subject, "[Test]")
	})

	staff.PostJSON(path+"/letters", map[string]any{"email": true, "sms": true}).AssertValid().AssertFlash("status", "letters.sent")
	client.AssertDatabaseHas("decision_letters", db.Values{
		"application_id": admit.ID, "kind": "offer", "locale": "fr", "emailed": true, "texted": true, "sent_by_id": registrar.ID,
	})
	client.AssertDatabaseHas("decision_letters", db.Values{"application_id": wait.ID, "kind": "waitlist", "emailed": true, "texted": false})
	client.AssertDatabaseHas("decision_letters", db.Values{"application_id": refuse.ID, "kind": "not_admitted", "emailed": false, "texted": false})
	client.AssertDatabaseHas("audit_events", db.Values{"action": "decision_letters.sent", "actor_id": registrar.ID})
	sent.AssertSentTo(&f.applicant, func(s notificationtest.Sent[admissions.LetterNotice]) bool {
		text, texted := s.Message[sms.Text]()
		return s.Mail != nil && strings.Contains(s.Mail.Subject, "Offre d'admission") && texted && strings.Contains(text.Body, "/apply/applications/"+itoa(admit.ID))
	})
	sent.AssertSentTimes[admissions.LetterNotice](3)
	staff.PostJSON(path+"/letters", map[string]any{"email": true}).AssertForbidden()

	letter := client.ActingAs(&f.applicant).Get(f.path + "/letter").Prop[admissions.Content]("letter")
	if !strings.HasPrefix(letter.Title, "Offre d'admission") || !strings.HasSuffix(letter.Reference, "/0001") || letter.Signer != dean.Name {
		t.Fatalf("the applicant's letter = %+v, want their French offer, numbered and signed by the Dean", letter)
	}
}
