package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/notificationtest"
	"go.laravel.com/sms"
	"go.laravel.com/webtest"

	"app/admissions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

const helpInbox = "/staff/students/requests"

func scan(name string) webtest.File {
	return webtest.File{Field: "file", Name: name, Content: []byte("%PDF-1.7 birth certificate")}
}

func requestOf(t *testing.T, client *laraveltest.Client, userID int64) models.HelpRequest {
	t.Helper()

	request, err := model.Query[models.HelpRequest]().WhereEq("user_id", userID).OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return request
}

func TestApplicantsAskForACorrectionAndFollowTheConversation(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	sent := notificationtest.New(client)
	f := admitted(t, client, 0)
	if err := model.Update(client.Context(), &f.applicant, db.Values{"phone": "+237677123456"}); err != nil {
		t.Fatal(err)
	}
	applicant := client.ActingAs(&f.applicant)

	applicant.Get("/apply/requests").AssertInertia("Apply/Requests").AssertProp("canAsk", true)
	applicant.Get("/apply/requests/create").AssertProp("application.id", f.application.ID)
	correction := map[string][]string{
		"application": {itoa(f.application.ID)}, "kind": {"correction"}, "field": {"name"},
		"requested_value": {f.applicant.Name + " Bih"}, "body": {"The GCE Board left out the h."},
	}
	applicant.Upload("/apply/requests", correction).AssertInvalid("file")
	same := map[string][]string{"application": {itoa(f.application.ID)}, "kind": {"correction"}, "field": {"name"}, "requested_value": {f.applicant.Name}}
	applicant.Upload("/apply/requests", same, scan("birth.pdf")).AssertInvalid("requested_value")
	applicant.Upload("/apply/requests", correction, scan("birth.pdf")).AssertRedirectContains("/apply/requests/")

	request := requestOf(t, client, f.applicant.ID)
	page := "/apply/requests/" + itoa(request.ID)
	if want := "HLP-" + itoa(int64(date.Today(client.Context()).Year)) + "-" + pad(request.ID); request.Number == nil || *request.Number != want ||
		request.Status != models.HelpNew || *request.CurrentValue != f.applicant.Name ||
		request.ReplyBy != admissions.WorkingDaysAfter(date.Today(client.Context()), admissions.ReplyDays) {
		t.Fatalf("request = %+v, want a numbered new correction due in two working days", request)
	}
	client.AssertDatabaseHas("audit_events", db.Values{"action": "help_request.sent", "subject_id": request.ID})
	sent.AssertSentTo(&f.applicant, func(s notificationtest.Sent[admissions.RequestNotice]) bool {
		text, texted := s.Message[sms.Text]()
		return texted && strings.Contains(text.Body, *request.Number) && strings.Contains(text.Body, page)
	})
	applicant.Get(page).AssertInertia("Apply/Request").AssertProp("thread.0.file.name", "birth.pdf")

	staff := client.ActingAs(&f.registrar)
	staff.Get(helpInbox).AssertInertia("Students/Requests").AssertProp("counts.open", 1).
		AssertProp("due.unassigned", 1).AssertProp("rows.data.0.id", request.ID)
	answers := helpInbox + "/" + itoa(request.ID) + "/answers"
	staff.PostJSON(answers, map[string]any{"body": "Slip says Bi.", "internal": true, "status": "needs_info"}).AssertInvalid("status")
	staff.PostJSON(answers, map[string]any{"body": "Desk 3 confirms the slip reads Bi.", "internal": true}).AssertValid()
	sent.AssertSentTimes[admissions.RequestNotice](1)
	if thread := applicant.Get(page).Prop[[]map[string]any]("thread"); len(thread) != 1 {
		t.Fatalf("the applicant sees %v, want their own message without the staff note", thread)
	}
	staff.Get(helpInbox+"/"+itoa(request.ID)).AssertProp("thread.1.internal", true).AssertProp("canManage", true)
	dean := client.ActingAs(&f.dean)
	if thread := dean.Get(helpInbox+"/"+itoa(request.ID)).AssertProp("hiddenNotes", 1).AssertProp("canManage", false).
		Prop[[]map[string]any]("thread"); len(thread) != 1 {
		t.Fatalf("the dean sees %v, want the staff note left out", thread)
	}
	dean.PostJSON(answers, map[string]any{"body": "Hello"}).AssertForbidden()

	ask := map[string]any{"body": "Please send a clear scan of the whole page.", "status": "needs_info"}
	staff.PostJSON(answers, ask).AssertInvalid("info_due_on")
	ask["info_due_on"] = date.Today(client.Context()).AddDays(4).String()
	staff.PostJSON(answers, ask).AssertValid()
	request = requestOf(t, client, f.applicant.ID)
	if request.Status != models.HelpNeedsInfo || request.AssignedToID == nil || *request.AssignedToID != f.registrar.ID || request.InfoDueOn == nil {
		t.Fatalf("request = %+v, want it waiting on the applicant and picked up by the registrar", request)
	}
	sent.AssertSentTimes[admissions.RequestNotice](2)

	applicant.PostJSON(page+"/replies", map[string]any{}).AssertInvalid("body")
	applicant.PostJSON(page+"/replies", map[string]any{"body": "Here is the full page."}).AssertRedirect(page)
	if request = requestOf(t, client, f.applicant.ID); request.Status != models.HelpReplied || request.InfoDueOn != nil {
		t.Fatalf("request = %+v, want it back with admissions once the applicant replied", request)
	}
	staff.Get(helpInbox).AssertProp("rows.data.0.status", "replied").AssertProp("rows.data.0.mine", true)

	staff.PostJSON(answers, map[string]any{"status": "resolved"}).AssertInvalid("body")
	staff.PostJSON(answers, map[string]any{"body": "Corrected. Bring the originals to the Registry.", "status": "resolved"}).AssertValid()
	sent.AssertSentTimes[admissions.RequestNotice](3)
	applicant.Get(page).AssertProp("request.status", "resolved")
	applicant.PostJSON(page+"/replies", map[string]any{"body": "Thanks"}).AssertForbidden()
	staff.PostJSON(answers, map[string]any{"body": "One more thing"}).AssertForbidden()
	staff.Get(helpInbox+"?tab=resolved").AssertProp("counts.resolved", 1).AssertProp("rows.data.0.id", request.ID)
}

func TestAQuestionNeedsASubjectAndAMessage(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	notificationtest.New(client)
	f := admitted(t, client, 0)
	applicant := client.ActingAs(&f.applicant)
	question := map[string]any{"application": f.application.ID, "kind": "other"}

	applicant.PostJSON("/apply/requests", question).AssertInvalid("subject", "body")
	question["subject"], question["body"] = "Is there a hostel for first years?", "I live far from campus."
	question["application"] = 999999
	applicant.PostJSON("/apply/requests", question).AssertInvalid("application")
	question["application"] = f.application.ID
	applicant.PostJSON("/apply/requests", question).AssertRedirectContains("/apply/requests/")
	if request := requestOf(t, client, f.applicant.ID); request.Kind != models.HelpOther || request.Field != nil {
		t.Fatalf("request = %+v, want a plain question", request)
	}
}

func TestRequestsStayWithTheirApplicantAndTheRolesFaculty(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	notificationtest.New(client)
	f := admitted(t, client, 0)
	client.ActingAs(&f.applicant).PostJSON("/apply/requests", map[string]any{
		"application": f.application.ID, "kind": "other", "subject": "Hostels", "body": "Is there one?",
	}).AssertRedirectContains("/apply/requests/")
	request := requestOf(t, client, f.applicant.ID)
	detail := helpInbox + "/" + itoa(request.ID)

	other := client.Create(factories.Faculty)
	elsewhere, _ := staffWith(t, client, "dean", models.ScopeFaculty, &other.ID)
	away := client.ActingAs(&elsewhere)
	away.Get(helpInbox).AssertProp("counts.open", 0)
	away.Get(detail).AssertNotFound()

	stranger, _ := staffWith(t, client, "applicant", models.ScopeSelf, nil)
	client.ActingAs(&stranger).Get("/apply/requests/" + itoa(request.ID)).AssertNotFound()
	client.ActingAs(&stranger).PostJSON("/apply/requests", map[string]any{
		"application": f.application.ID, "kind": "other", "subject": "Hostels", "body": "Is there one?",
	}).AssertInvalid("application")
	client.ActingAs(&stranger).Get("/apply/requests/create").AssertRedirect("/apply/applications")

	lecturer, _ := staffWith(t, client, "lecturer", models.ScopeCourseOffering, nil)
	client.ActingAs(&lecturer).Get(helpInbox).AssertForbidden()
	client.ActingAs(&f.applicant).Get(detail).AssertForbidden()
}

func TestNameCorrectionsChangeTheRecordOnlyOnceASecondOfficerApproves(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	sent := notificationtest.New(client)
	f := admitted(t, client, 0)
	second, _ := staffWith(t, client, "registrar", models.ScopeUniversity, nil)
	was, corrected := f.applicant.Name, f.applicant.Name+" Bih"
	client.ActingAs(&f.applicant).Upload("/apply/requests", map[string][]string{
		"application": {itoa(f.application.ID)}, "kind": {"correction"}, "field": {"name"}, "requested_value": {corrected},
	}, scan("birth.pdf")).AssertRedirectContains("/apply/requests/")
	request := requestOf(t, client, f.applicant.ID)
	page := helpInbox + "/" + itoa(request.ID)
	applicantPage := "/apply/requests/" + itoa(request.ID)
	name := func() string {
		t.Helper()
		user, err := model.Find[models.User](client.Context(), f.applicant.ID)
		if err != nil {
			t.Fatal(err)
		}
		return user.Name
	}

	officer := client.ActingAs(&f.registrar)
	officer.Get(page).AssertProp("correction.can_send", true).AssertProp("correction.approvers.0", second.Name)
	officer.PostJSON(page+"/corrections", map[string]any{}).AssertInvalid("checked", "record_note")
	note := `A Level slip shows "Bi"; birth certificate shows "Bih". Same person.`
	officer.PostJSON(page+"/corrections", map[string]any{"checked": true, "record_note": note}).AssertRedirect(page)

	request = requestOf(t, client, f.applicant.ID)
	if request.Status != models.HelpAwaiting || request.CheckedByID == nil || *request.CheckedByID != f.registrar.ID ||
		request.ApprovalRequestID == nil || name() != was {
		t.Fatalf("request = %+v, name = %q, want it waiting for approval with the record unchanged", request, name())
	}
	client.AssertDatabaseHas("audit_events", db.Values{"action": "help_request.sent_for_approval", "subject_id": request.ID})
	client.ActingAs(&f.applicant).Get(applicantPage).AssertProp("request.status", "in_review").AssertProp("request.record_note", nil)
	sent.AssertSentTimes[admissions.RequestNotice](1)

	officer.Get(page).AssertProp("correction.own_correction", true).AssertProp("correction.can_decide", false)
	officer.PostJSON(page+"/correction-approvals", map[string]any{}).AssertForbidden()
	officer.PostJSON(helpInbox+"/"+itoa(request.ID)+"/answers", map[string]any{"body": "Done", "status": "resolved"}).AssertForbidden()
	if name() != was {
		t.Fatal("the officer who checked the documents approved their own correction")
	}

	approver := client.ActingAs(&second)
	approver.Get(page).AssertProp("correction.can_decide", true).AssertProp("correction.checked_by", f.registrar.Name)
	approver.PostJSON(page+"/correction-returns", map[string]any{}).AssertInvalid("comment")
	approver.PostJSON(page+"/correction-returns", map[string]any{"comment": "Attach the A Level slip too."}).AssertRedirect(page)
	if request = requestOf(t, client, f.applicant.ID); request.Status != models.HelpInReview || name() != was {
		t.Fatalf("request = %+v, want it back with the officer and the record unchanged", request)
	}
	client.AssertDatabaseHas("help_messages", db.Values{"help_request_id": request.ID, "event": "sent_back", "body": "Attach the A Level slip too.", "internal": true})

	officer.PostJSON(page+"/corrections", map[string]any{"checked": true, "record_note": note}).AssertRedirect(page)
	approver.PostJSON(page+"/correction-approvals", map[string]any{}).AssertRedirect(page)
	request = requestOf(t, client, f.applicant.ID)
	if request.Status != models.HelpResolved || request.CorrectedAt == nil || request.ResolvedAt == nil || name() != corrected {
		t.Fatalf("request = %+v, name = %q, want the record corrected and the request resolved", request, name())
	}
	client.AssertDatabaseHas("audit_events", db.Values{"action": "help_request.corrected", "subject_id": request.ID, "actor_id": second.ID})
	client.AssertDatabaseHas("audit_events", db.Values{"action": "application.corrected", "subject_id": f.application.ID})
	sent.AssertSentTimes[admissions.RequestNotice](2)
	renamed, err := model.Find[models.User](client.Context(), f.applicant.ID)
	if err != nil {
		t.Fatal(err)
	}
	sent.AssertSentTo(&renamed, func(s notificationtest.Sent[admissions.RequestNotice]) bool {
		return s.Notification.Status == models.HelpCorrected
	})
	client.ActingAs(&f.applicant).Get(applicantPage).AssertProp("request.status", "resolved")
	approver.PostJSON(page+"/correction-approvals", map[string]any{}).AssertForbidden()
}

func TestADateOfBirthCorrectionApprovedFromTheInboxUpdatesTheApplication(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	notificationtest.New(client)
	f := admitted(t, client, 0)
	second, _ := staffWith(t, client, "registrar", models.ScopeUniversity, nil)
	client.ActingAs(&f.applicant).Upload("/apply/requests", map[string][]string{
		"application": {itoa(f.application.ID)}, "kind": {"correction"}, "field": {"date_of_birth"}, "requested_value": {"2006-03-14"},
	}, scan("birth.pdf")).AssertRedirectContains("/apply/requests/")
	request := requestOf(t, client, f.applicant.ID)
	page := helpInbox + "/" + itoa(request.ID)

	client.ActingAs(&f.registrar).PostJSON(page+"/corrections", map[string]any{"checked": true, "record_note": "Birth certificate reads 14 March 2006."}).AssertRedirect(page)
	request = requestOf(t, client, f.applicant.ID)
	client.ActingAs(&second).Post("/staff/inbox/"+itoa(*request.ApprovalRequestID)+"/approval", nil).AssertRedirect("/staff/inbox")

	application, err := model.Find[models.Application](client.Context(), f.application.ID)
	if err != nil {
		t.Fatal(err)
	}
	if application.DateOfBirth == nil || application.DateOfBirth.String() != "2006-03-14" {
		t.Fatalf("date of birth = %v, want the approved correction", application.DateOfBirth)
	}
	if request = requestOf(t, client, f.applicant.ID); request.Status != models.HelpResolved {
		t.Fatalf("request = %+v, want it resolved once approved", request)
	}
}
