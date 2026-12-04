package feature_test

import (
	"slices"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/admissions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

type applicationFixture struct {
	applicant  models.User
	intake     models.AdmissionIntake
	onFile     []models.Programme
	concours   models.Programme
	other      models.Programme
	path       string
	submission string
}

// takingApplications opens an intake from yesterday for a month, with two
// on-file programmes and one by entrance exam, and starts the applicant's
// draft.
func takingApplications(t *testing.T, client *laraveltest.Client, formFee int64) applicationFixture {
	t.Helper()

	applicant, _ := staffWith(t, client, "applicant", models.ScopeSelf, nil)
	registrar := client.Create(factories.User)
	year := client.Create(factories.AcademicYear)
	today := date.Today(client.Context())
	opens, closes := today.AddDays(-1), today.AddDays(30)
	record := models.AdmissionIntake{
		AcademicYearID: year.ID, Code: "INT-T-" + itoa(year.ID), Name: "Main intake", Status: models.IntakeOpen,
		OpensOn: &opens, ClosesOn: &closes, MaxChoices: 3, FormFee: formFee,
		Documents: db.NewJSON([]models.IntakeDocument{
			{Key: "birth_certificate", Label: "Birth certificate", LabelFr: "Acte de naissance", Required: true},
			{Key: "photo", Label: "Passport photo", LabelFr: "Photo", Required: false},
		}),
		CreatedByID: registrar.ID,
	}
	if err := model.Create(client.Context(), &record); err != nil {
		t.Fatal(err)
	}
	f := applicationFixture{applicant: applicant, intake: record, other: client.Create(factories.Programme)}
	for i := range 3 {
		p := client.Create(factories.Programme)
		route := models.RouteOnFile
		if i == 2 {
			route, f.concours = models.RouteConcours, p
		} else {
			f.onFile = append(f.onFile, p)
		}
		offer := models.IntakeProgramme{AdmissionIntakeID: record.ID, ProgrammeID: p.ID, Places: 40, Route: route}
		if err := model.Create(client.Context(), &offer); err != nil {
			t.Fatal(err)
		}
	}

	client.ActingAs(&applicant).PostJSON("/apply/applications", map[string]any{"admission_intake_id": record.ID})
	application, err := model.Query[models.Application]().WhereEq("user_id", applicant.ID).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	f.path = "/apply/applications/" + itoa(application.ID)
	f.submission = f.path + "/submission"

	return f
}

func personal(overrides map[string]any) map[string]any {
	values := map[string]any{
		"date_of_birth": "2007-03-03", "sex": "female", "nationality": "Cameroonian",
		"region_of_origin": "north_west", "town_of_origin": "Bamenda", "id_type": "national_id", "id_last4": "4567",
		"address": "Up Station, Bamenda", "emergency_name": "Achu Peter", "emergency_relationship": "father",
		"emergency_phone": "6 70 98 76 54",
	}
	for k, v := range overrides {
		values[k] = v
	}

	return values
}

func gce(year string) map[string]any {
	return map[string]any{
		"kind": "gce",
		"advanced": map[string]any{"session": year, "centre": "Bamenda", "candidate": "0213", "subjects": []map[string]any{
			{"subject": "Mathematics", "grade": "B"}, {"subject": "Physics", "grade": "C"},
		}},
		"ordinary": map[string]any{"session": "2024", "centre": "Bamenda", "subjects": []map[string]any{
			{"subject": "English Language", "grade": "C"}, {"subject": "Mathematics", "grade": "A"},
		}},
	}
}

func application(t *testing.T, client *laraveltest.Client, f applicationFixture) models.Application {
	t.Helper()

	got, err := model.Query[models.Application]().With("intake", "choices", "documents").WhereEq("user_id", f.applicant.ID).
		OrderBy("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return got
}

func TestAnApplicantStartsOneApplicationPerIntake(t *testing.T) {
	client := tests.New(t)
	f := takingApplications(t, client, 10000)
	draft := application(t, client, f)

	if draft.Status != models.ApplicationDraft || draft.Number == nil || *draft.Number != "APP-"+itoa(int64(date.Today(client.Context()).Year))+"-"+pad(draft.ID) {
		t.Fatalf("application = %+v, want a numbered draft", draft)
	}
	client.ActingAs(&f.applicant).PostJSON("/apply/applications", map[string]any{"admission_intake_id": f.intake.ID}).AssertRedirect(f.path)
	client.ActingAs(&f.applicant).Get("/apply/applications").AssertRedirect(f.path)
	client.ActingAs(&f.applicant).Get("/home").AssertRedirect("/apply/applications")
	client.ActingAs(&f.applicant).Get(f.path).AssertInertia("Apply/Application").AssertProp("editable", true)
	client.AssertDatabaseCount("applications", 1)
	client.AssertDatabaseHas("audit_events", db.Values{"action": "application.started", "actor_id": f.applicant.ID})

	newcomer, _ := staffWith(t, client, "applicant", models.ScopeSelf, nil)
	start := client.ActingAs(&newcomer).Get("/apply/applications").AssertInertia("Apply/Start")
	if intakes := start.Prop[[]any]("intakes"); len(intakes) != 1 {
		t.Fatalf("intakes = %v, want the one taking applications", intakes)
	}
}

func pad(id int64) string {
	s := itoa(id)
	for len(s) < 5 {
		s = "0" + s
	}

	return s
}

func TestOnlyApplicantsUseTheFormAndOnlyTheirOwn(t *testing.T) {
	client := tests.New(t)
	f := takingApplications(t, client, 0)
	student, _ := staffWith(t, client, "student", models.ScopeSelf, nil)
	registrar, _ := staffWith(t, client, "registrar", models.ScopeUniversity, nil)
	stranger, _ := staffWith(t, client, "applicant", models.ScopeSelf, nil)

	client.ActingAs(&student).Get("/apply/applications").AssertForbidden()
	client.ActingAs(&registrar).Get(f.path).AssertForbidden()
	client.ActingAs(&stranger).Get(f.path).AssertNotFound()
	client.ActingAs(&stranger).PutJSON(f.path+"/personal", personal(nil)).AssertNotFound()
	client.NewBrowser().Get(f.path).AssertRedirect("/login")
}

func TestPersonalDetailsAreChecked(t *testing.T) {
	client := tests.New(t)
	f := takingApplications(t, client, 0)
	as := client.ActingAs(&f.applicant)

	as.PutJSON(f.path+"/personal", personal(map[string]any{"sex": "other"})).AssertInvalid("sex")
	as.PutJSON(f.path+"/personal", personal(map[string]any{"id_last4": "45A7"})).AssertInvalid("id_last4")
	as.PutJSON(f.path+"/personal", personal(map[string]any{"date_of_birth": date.Today(client.Context()).AddDays(-3000).String()})).AssertInvalid("date_of_birth")
	as.PutJSON(f.path+"/personal", personal(map[string]any{"region_of_origin": ""})).AssertInvalid("region_of_origin")
	as.PutJSON(f.path+"/personal", personal(map[string]any{"emergency_phone": "call me"})).AssertInvalid("emergency_phone")

	as.PutJSON(f.path+"/personal", personal(map[string]any{"nationality": "Nigerian", "region_of_origin": "north_west"})).AssertValid()
	got := application(t, client, f)
	if got.RegionOfOrigin != nil || got.EmergencyPhone == nil || *got.EmergencyPhone != "+237670987654" {
		t.Fatalf("application = %+v, want no region for a Nigerian and a normalised phone", got)
	}
	client.AssertDatabaseHas("audit_events", db.Values{"action": "application.personal_saved", "after": nil})
}

func TestChoicesStayWithinTheIntake(t *testing.T) {
	client := tests.New(t)
	f := takingApplications(t, client, 0)
	as := client.ActingAs(&f.applicant)
	path := f.path + "/choices"

	as.PutJSON(path, map[string]any{"choices": []int64{}}).AssertInvalid("choices")
	as.PutJSON(path, map[string]any{"choices": []int64{f.other.ID}}).AssertInvalid("choices.0")
	as.PutJSON(path, map[string]any{"choices": []int64{f.onFile[0].ID, f.onFile[0].ID}}).AssertInvalid("choices.1")
	as.PutJSON(path, map[string]any{"choices": []int64{f.onFile[0].ID, f.concours.ID}}).AssertInvalid("choices")
	as.PutJSON(path, map[string]any{"choices": []int64{f.onFile[0].ID, f.onFile[1].ID, f.concours.ID, f.other.ID}}).AssertInvalid("choices")

	as.PutJSON(path, map[string]any{"choices": []int64{f.onFile[1].ID, f.onFile[0].ID}}).AssertValid()
	as.PutJSON(path, map[string]any{"choices": []int64{f.onFile[1].ID, f.onFile[0].ID}}).AssertValid()
	client.AssertDatabaseCount("application_choices", 2)
	client.AssertDatabaseHas("application_choices", db.Values{"programme_id": f.onFile[1].ID, "rank": 1})
	client.AssertDatabaseHas("application_choices", db.Values{"programme_id": f.onFile[0].ID, "rank": 2})

	as.PutJSON(path, map[string]any{"choices": []int64{f.concours.ID}}).AssertValid()
	client.AssertDatabaseCount("application_choices", 1)
}

func TestExamResultsAreChecked(t *testing.T) {
	client := tests.New(t)
	f := takingApplications(t, client, 0)
	as := client.ActingAs(&f.applicant)
	path := f.path + "/exam"
	thisYear := itoa(int64(date.Today(client.Context()).Year))

	as.PutJSON(path, map[string]any{"kind": "waec"}).AssertInvalid("kind")
	as.PutJSON(path, gce("1990")).AssertInvalid("advanced.session")
	noSubjects := gce(thisYear)
	noSubjects["advanced"].(map[string]any)["subjects"] = []any{}
	as.PutJSON(path, noSubjects).AssertInvalid("advanced.subjects")
	badGrade := gce(thisYear)
	badGrade["ordinary"].(map[string]any)["subjects"] = []map[string]any{{"subject": "French", "grade": "Z"}}
	as.PutJSON(path, badGrade).AssertInvalid("ordinary.subjects.0")

	bac := map[string]any{
		"kind":     "bac",
		"advanced": map[string]any{"session": thisYear, "centre": "Dschang", "series": "C", "candidate": "0871", "average": "21", "mention": "assez_bien", "subjects": []any{map[string]any{"subject": "x", "grade": "A"}}},
		"ordinary": map[string]any{"session": "2025", "centre": "Dschang", "series": "C"},
	}
	as.PutJSON(path, bac).AssertInvalid("advanced.average")
	bac["advanced"].(map[string]any)["average"] = "13,42"
	as.PutJSON(path, bac).AssertValid()

	got := application(t, client, f)
	if got.Exam == nil || got.Exam.V.Kind != models.ExamBac || got.Exam.V.Advanced.Average != "13.42" || len(got.Exam.V.Advanced.Subjects) != 0 {
		t.Fatalf("exam = %+v, want the Bac kept without subjects", got.Exam)
	}
	as.PutJSON(path, gce(thisYear)).AssertValid()
}

func TestApplicantsUploadTheDocumentsTheIntakeAsksFor(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	f := takingApplications(t, client, 0)
	as := client.ActingAs(&f.applicant)
	path := f.path + "/documents"
	pdf := func(name string) webtest.File {
		return webtest.File{Field: "file", Name: name, Content: []byte("%PDF-1.7 birth certificate")}
	}

	as.Upload(path, map[string][]string{"key": {"diploma"}}, pdf("a.pdf")).AssertInvalid("key")
	as.Upload(path, map[string][]string{"key": {"birth_certificate"}}, webtest.File{Field: "file", Name: "a.exe", Content: []byte("MZ")}).AssertInvalid("file")
	as.Upload(path, map[string][]string{"key": {"birth_certificate"}}, pdf("first.pdf")).AssertValid()
	as.Upload(path, map[string][]string{"key": {"birth_certificate"}}, pdf("second.pdf")).AssertValid()

	got := application(t, client, f)
	if len(got.Documents) != 1 {
		t.Fatalf("documents = %+v, want the second upload to replace the first", got.Documents)
	}
	file, err := model.Find[models.StoredFile](client.Context(), got.Documents[0].StoredFileID)
	if err != nil || file.OriginalName != "second.pdf" {
		t.Fatalf("file = %+v (%v), want second.pdf", file, err)
	}
	as.Get("/files/" + itoa(file.ID)).AssertOK()

	as.Delete(f.path + "/documents/" + itoa(got.Documents[0].ID)).AssertValid()
	client.AssertDatabaseCount("application_documents", 0)
	client.AssertDatabaseHas("audit_events", db.Values{"action": "application.document_removed"})
}

func complete(t *testing.T, client *laraveltest.Client, f applicationFixture) {
	t.Helper()

	as := client.ActingAs(&f.applicant)
	as.PutJSON(f.path+"/personal", personal(nil)).AssertValid()
	as.PutJSON(f.path+"/choices", map[string]any{"choices": []int64{f.onFile[0].ID}}).AssertValid()
	as.PutJSON(f.path+"/exam", gce(itoa(int64(date.Today(client.Context()).Year)))).AssertValid()
	as.Upload(f.path+"/documents", map[string][]string{"key": {"birth_certificate"}},
		webtest.File{Field: "file", Name: "birth.pdf", Content: []byte("%PDF-1.7")}).AssertValid()
}

func TestAnApplicationIsSubmittedOnlyWhenComplete(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	f := takingApplications(t, client, 0)
	as := client.ActingAs(&f.applicant)

	as.Post(f.submission, nil).AssertInvalid("personal")
	problems := admissions.Missing(application(t, client, f))
	if len(problems) != 4 || !slices.ContainsFunc(problems, func(p admissions.Problem) bool { return p.Field == "birth_certificate" }) {
		t.Fatalf("problems = %+v, want every step and the required document", problems)
	}

	complete(t, client, f)
	as.Post(f.submission, nil).AssertRedirect(f.path).AssertFlash("status", "applicationSubmitted")
	got := application(t, client, f)
	if got.Status != models.ApplicationSubmitted || got.SubmittedAt == nil {
		t.Fatalf("application = %+v, want it submitted", got)
	}
	client.AssertDatabaseHas("audit_events", db.Values{"action": "application.submitted", "actor_id": f.applicant.ID})

	as.PutJSON(f.path+"/choices", map[string]any{"choices": []int64{f.onFile[1].ID}}).AssertForbidden()
	as.Post(f.submission, nil).AssertForbidden()
	as.Get(f.path).AssertProp("editable", false)
}

func momoFee() map[string]any {
	return map[string]any{"channel": "mtn_momo", "phone": "677123456"}
}

func TestPayingTheFeeSubmitsTheApplication(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	f := takingApplications(t, client, 10000)
	as := client.ActingAs(&f.applicant)
	pay := f.path + "/payment"

	as.PostJSON(pay, momoFee()).AssertInvalid("personal")
	complete(t, client, f)
	as.Post(f.submission, nil).AssertForbidden()
	as.PostJSON(pay, map[string]any{"channel": "bank", "phone": "677123456"}).AssertInvalid("channel")
	as.PostJSON(pay, map[string]any{"channel": "mtn_momo", "phone": "1234"}).AssertInvalid("phone")

	as.PostJSON(pay, momoFee()).AssertValid()
	got := application(t, client, f)
	payment := latestPayment(t, client, f.applicant.ID)
	if got.FeePaymentID == nil || *got.FeePaymentID != payment.ID || payment.Amount != 10000 || payment.Status != models.PaymentPending {
		t.Fatalf("application %+v, payment %+v: want a pending 10,000 XAF fee payment", got, payment)
	}
	if got.Status != models.ApplicationDraft {
		t.Fatalf("status = %s while the prompt waits, want draft", got.Status)
	}
	as.PutJSON(f.path+"/choices", map[string]any{"choices": []int64{f.onFile[1].ID}}).AssertForbidden()
	as.PostJSON(pay, momoFee()).AssertForbidden()

	client.Travel(9 * time.Second)
	as.Get(f.path).AssertProp("application.status", "submitted").AssertProp("application.fee_payment.status", "succeeded")
	if got := balance(t, client, f.applicant.ID); got != 0 {
		t.Fatalf("balance = %d, want the fee charged and paid", got)
	}
	client.AssertDatabaseHas("ledger_entries", db.Values{"user_id": f.applicant.ID, "kind": "charge", "amount": 10000})
	client.AssertDatabaseHas("audit_events", db.Values{"action": "application.fee_requested", "actor_id": f.applicant.ID})
	client.AssertDatabaseHas("audit_events", db.Values{"action": "application.submitted"})
	as.PostJSON(pay, momoFee()).AssertForbidden()
}

func TestAFeePromptCanBeCancelledAndTriedAgain(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"), laraveltest.Env(map[string]string{"PAYMENTS_FAKE_DELAY_SECONDS": "600"}))
	f := takingApplications(t, client, 10000)
	complete(t, client, f)
	as := client.ActingAs(&f.applicant)

	as.PostJSON(f.path+"/payment", momoFee()).AssertValid()
	as.DeleteJSON(f.path+"/payment", nil).AssertValid()
	as.DeleteJSON(f.path+"/payment", nil).AssertInvalid("payment")
	as.Get(f.path).AssertProp("editable", true).AssertProp("application.fee_payment.status", "failed")

	as.PostJSON(f.path+"/payment", momoFee()).AssertValid()
	if got := application(t, client, f); got.Status != models.ApplicationDraft {
		t.Fatalf("status = %s, want draft until the payer approves", got.Status)
	}
	if got := balance(t, client, f.applicant.ID); got != 0 {
		t.Fatalf("balance = %d, want nothing charged before paying", got)
	}
}

func TestTheScheduledCheckSubmitsAPaidApplication(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	f := takingApplications(t, client, 10000)
	complete(t, client, f)

	client.ActingAs(&f.applicant).PostJSON(f.path+"/payment", momoFee()).AssertValid()
	client.Travel(9 * time.Second)
	client.Command("payments:check").AssertSuccessful()
	if got := application(t, client, f); got.Status != models.ApplicationSubmitted || got.SubmittedAt == nil {
		t.Fatalf("application = %+v, want it submitted once paid", got)
	}
}

func TestADraftLocksWhenTheIntakeCloses(t *testing.T) {
	client := tests.New(t)
	f := takingApplications(t, client, 0)

	client.Travel(32 * 24 * time.Hour)
	client.ActingAs(&f.applicant).PutJSON(f.path+"/personal", personal(nil)).AssertForbidden()
	client.ActingAs(&f.applicant).Get(f.path).AssertProp("editable", false)
	client.ActingAs(&f.applicant).PostJSON("/apply/applications", map[string]any{"admission_intake_id": f.intake.ID}).AssertForbidden()
}

func submitted(t *testing.T, client *laraveltest.Client, f applicationFixture) {
	t.Helper()

	complete(t, client, f)
	client.ActingAs(&f.applicant).Post(f.submission, nil).AssertRedirect(f.path)
}

func TestContactDetailsAndDocumentsChangeAfterSubmittingUntilTheIntakeCloses(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	f := takingApplications(t, client, 0)
	submitted(t, client, f)
	as := client.ActingAs(&f.applicant)
	contact := map[string]any{
		"address": "Mile 4, Nkwen", "emergency_name": "Achu Mary",
		"emergency_relationship": "mother", "emergency_phone": "677000111",
	}

	as.Get(f.path).AssertProp("amendable", true).AssertProp("withdrawable", true)
	as.PutJSON(f.path+"/contact", map[string]any{"address": ""}).AssertInvalid("address")
	as.PutJSON(f.path+"/contact", contact).AssertValid()
	got := application(t, client, f)
	if *got.Address != "Mile 4, Nkwen" || *got.EmergencyPhone != "+237677000111" {
		t.Fatalf("application = %+v, want the new contact details", got)
	}
	client.AssertDatabaseHas("audit_events", db.Values{"action": "application.contact_updated", "actor_id": f.applicant.ID})

	as.PutJSON(f.path+"/personal", personal(nil)).AssertForbidden()
	as.PutJSON(f.path+"/choices", map[string]any{"choices": []int64{f.onFile[1].ID}}).AssertForbidden()
	as.Upload(f.path+"/documents", map[string][]string{"key": {"birth_certificate"}},
		webtest.File{Field: "file", Name: "clearer.pdf", Content: []byte("%PDF-1.7")}).AssertValid()
	client.AssertDatabaseHas("audit_events", db.Values{"action": "application.document_replaced"})
	document := application(t, client, f).Documents[0]
	as.DeleteJSON(f.path+"/documents/"+itoa(document.ID), nil).AssertForbidden()

	client.Travel(32 * 24 * time.Hour)
	as.Get(f.path).AssertProp("amendable", false)
	as.PutJSON(f.path+"/contact", contact).AssertForbidden()
	as.Upload(f.path+"/documents", map[string][]string{"key": {"photo"}},
		webtest.File{Field: "file", Name: "photo.png", Content: []byte("\x89PNG\r\n\x1a\n")}).AssertForbidden()
}

func TestAnApplicantWithdrawsAndMayApplyAgain(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	f := takingApplications(t, client, 0)
	as := client.ActingAs(&f.applicant)

	as.PostJSON(f.path+"/withdrawal", nil).AssertForbidden()
	submitted(t, client, f)
	as.PostJSON(f.path+"/withdrawal", map[string]any{"reason": "I got a place at another university"}).
		AssertRedirect(f.path).AssertFlash("status", "applicationWithdrawn")
	got := application(t, client, f)
	if got.Status != models.ApplicationWithdrawn || got.WithdrawnAt == nil || *got.WithdrawReason != "I got a place at another university" {
		t.Fatalf("application = %+v, want it withdrawn with the reason", got)
	}
	client.AssertDatabaseHas("audit_events", db.Values{"action": "application.withdrawn", "actor_id": f.applicant.ID})
	as.PostJSON(f.path+"/withdrawal", nil).AssertForbidden()
	as.Get(f.path).AssertProp("amendable", false).AssertProp("withdrawable", false)

	as.PostJSON("/apply/applications", map[string]any{"admission_intake_id": f.intake.ID})
	again, err := model.Query[models.Application]().WhereEq("user_id", f.applicant.ID).
		WhereEq("status", models.ApplicationDraft).Sole(client.Context())
	if err != nil {
		t.Fatalf("no new draft after withdrawing: %v", err)
	}
	as.Get("/apply/applications").AssertRedirect("/apply/applications/" + itoa(again.ID))
	as.PostJSON("/apply/applications", map[string]any{"admission_intake_id": f.intake.ID}).
		AssertRedirect("/apply/applications/" + itoa(again.ID))
}
