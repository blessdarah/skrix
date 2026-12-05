package feature_test

import (
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/notificationtest"

	"app/admissions"
	"app/models"
	"app/tests"
)

func TestApplicantsReadTheirDecisionOnlyOnceTheDeanApproves(t *testing.T) {
	client := tests.New(t)
	notificationtest.New(client)
	f := takingApplications(t, client, 0)
	programme := f.onFile[0]
	faculty := facultyOf(t, client, programme)
	registrar, _ := staffWith(t, client, "registrar", models.ScopeUniversity, nil)
	dean, _ := staffWith(t, client, "dean", models.ScopeFaculty, &faculty)
	staff := client.ActingAs(&registrar)

	admit, err := model.Query[models.Application]().WhereEq("user_id", f.applicant.ID).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if err := model.Update(client.Context(), &admit, db.Values{"status": models.ApplicationInVetting, "submitted_at": now}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.ApplicationChoice{ApplicationID: admit.ID, Rank: 1, ProgrammeID: programme.ID}); err != nil {
		t.Fatal(err)
	}
	refusedUser, _ := staffWith(t, client, "applicant", models.ScopeSelf, nil)
	refuse := vetted(t, client, f, programme)
	if _, err := model.Query[models.Application]().WhereEq("id", refuse.ID).Update(client.Context(), db.Values{"user_id": refusedUser.ID}); err != nil {
		t.Fatal(err)
	}

	applicant, refused := client.ActingAs(&f.applicant), client.ActingAs(&refusedUser)
	decision := f.path + "/decision"
	staff.PostJSON(decisions, decide([]int64{admit.ID}, "shortlisted", nil, f.intake.ID)).AssertValid()
	staff.PostJSON(decisions, decide([]int64{refuse.ID}, "not_admitted", map[string]any{"note": "Below the entry rules."}, f.intake.ID)).AssertValid()
	closeIntake(t, client, f.intake)
	staff.PostJSON(lists, map[string]any{"intake": f.intake.ID, "faculty_id": faculty}).AssertValid()
	applicant.Get(decision).AssertNotFound()

	list, err := model.Query[models.AdmissionList]().WhereEq("faculty_id", faculty).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := lists + "/" + itoa(list.ID)
	client.ActingAs(&dean).PostJSON(path+"/approval", nil).AssertRedirect(path)

	applicant.Get(decision).AssertInertia("Apply/Decision").
		AssertProp("outcome.status", "admitted").AssertProp("outcome.programme.code", programme.Code).
		AssertProp("outcome.rank", float64(1)).AssertProp("outcome.note", "").AssertProp("outcome.letter", nil)
	applicant.Get(f.path + "/letter").AssertNotFound()
	applicant.Get(f.path + "/letter/pdf").AssertNotFound()
	refused.Get("/apply/applications/"+itoa(refuse.ID)+"/decision").AssertInertia("Apply/Decision").
		AssertProp("outcome.status", "not_admitted").AssertProp("outcome.note", "Below the entry rules.")
	refused.Get(decision).AssertNotFound()

	if err := model.Update(client.Context(), &f.applicant, db.Values{"locale": "fr"}); err != nil {
		t.Fatal(err)
	}
	staff.PostJSON(path+"/letters", map[string]any{"email": true, "sms": false}).AssertValid()
	applicant.Get(decision).AssertProp("outcome.letter.kind", "offer")

	french := applicant.Get(f.path+"/letter").AssertInertia("Apply/Letter").AssertProp("language", "fr").Prop[admissions.Content]("letter")
	if !strings.HasPrefix(french.Title, "Offre d'admission") || !strings.HasSuffix(french.Reference, "/0001") || french.Signer != dean.Name {
		t.Fatalf("letter = %+v, want the French offer as sent, signed by the Dean", french)
	}
	english := applicant.Get(f.path+"/letter?locale=en").AssertProp("language", "en").Prop[admissions.Content]("letter")
	if !strings.HasPrefix(english.Title, "Offer of admission") || english.Reference != french.Reference {
		t.Fatalf("letter = %+v, want the same letter in English", english)
	}

	record, err := model.Query[models.DecisionLetter]().WhereEq("application_id", admit.ID).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^[A-Z0-9]{1,4}-[2-9A-HJ-NP-Z]{4}-[2-9A-HJ-NP-Z]{4}$`).MatchString(record.VerificationCode) {
		t.Fatalf("verification code = %q, want PREFIX-XXXX-XXXX", record.VerificationCode)
	}
	applicant.Get(f.path+"/letter").AssertProp("verification.code", record.VerificationCode)

	filename := strings.ReplaceAll(record.Reference, "/", "-") + ".pdf"
	pdf := applicant.Get(f.path + "/letter/pdf").AssertOK().AssertDownload(filename).AssertHeader("Content-Type", "application/pdf")
	if !strings.HasPrefix(pdf.Body, "%PDF-") {
		t.Fatalf("download starts %q, want a PDF", pdf.Body[:min(len(pdf.Body), 10)])
	}
	refused.Get(f.path + "/letter/pdf").AssertNotFound()

	typed := strings.ToLower(strings.ReplaceAll(record.VerificationCode, "-", " "))
	client.Get("/verify?code=" + url.QueryEscape(typed)).AssertRedirect("/verify/" + admissions.NormalizeCode(record.VerificationCode))
	client.Get("/verify/"+admissions.NormalizeCode(record.VerificationCode)).AssertInertia("Verify/Show").
		AssertProp("letter.code", record.VerificationCode).AssertProp("letter.kind", "offer").
		AssertProp("letter.reference", record.Reference).AssertProp("letter.applicant", f.applicant.Name).
		AssertProp("letter.programme.code", programme.Code).AssertProp("letter.signer", dean.Name)
	client.Get("/verify/HU-0000-0000").AssertInertia("Verify/Show").AssertProp("letter", nil)
	client.Get("/verify").AssertInertia("Verify/Index")
}
