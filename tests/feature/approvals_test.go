package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type chainFixture struct {
	request              models.ApprovalRequest
	submitter, hod, dean models.User
}

// curriculumChain sets up a curriculum waiting on its HOD, then its Dean,
// as T2.6 will submit them.
func curriculumChain(t *testing.T, client *laraveltest.Client) chainFixture {
	t.Helper()

	department := client.Create(factories.Department)
	submitter, _ := staffWith(t, client, "lecturer", models.ScopeCourseOffering, new(int64(1)))
	hod, _ := staffWith(t, client, "head_of_department", models.ScopeDepartment, &department.ID)
	dean, _ := staffWith(t, client, "dean", models.ScopeFaculty, &department.FacultyID)

	chain := []models.ApprovalStep{
		{Label: "Head of Department", RoleKey: "head_of_department", ScopeType: models.ScopeDepartment, ScopeID: &department.ID},
		{Label: "Dean", RoleKey: "dean", ScopeType: models.ScopeFaculty, ScopeID: &department.FacultyID},
	}
	first := chain[0]
	request := models.ApprovalRequest{
		SubjectType: "curriculum", SubjectID: 1, Title: "BSc Computer Science, 2027 intake",
		Chain: db.NewJSON(chain), SubmittedByID: submitter.ID,
		WaitingRoleKey: &first.RoleKey, WaitingScopeType: &first.ScopeType, WaitingScopeID: first.ScopeID,
	}
	if err := model.Create(client.Context(), &request); err != nil {
		t.Fatal(err)
	}

	return chainFixture{request, submitter, hod, dean}
}

func reload(t *testing.T, client *laraveltest.Client, request models.ApprovalRequest) models.ApprovalRequest {
	t.Helper()

	fresh, err := model.Find[models.ApprovalRequest](client.Context(), request.ID)
	if err != nil {
		t.Fatal(err)
	}

	return fresh
}

func TestARequestWaitsInTheCurrentApproversInbox(t *testing.T) {
	client := tests.New(t)
	c := curriculumChain(t, client)

	inbox := client.ActingAs(&c.hod).Get("/staff/inbox").AssertInertia("Staff/Inbox")
	if items := inbox.Prop[[]map[string]any]("items"); len(items) != 1 || items[0]["step"] != "Head of Department" {
		t.Errorf("HOD inbox = %v, want the curriculum at the HOD step", items)
	}

	if items := client.ActingAs(&c.dean).Get("/staff/inbox").Prop[[]any]("items"); len(items) != 0 {
		t.Errorf("the Dean's turn hasn't come yet, got %v", items)
	}
}

func TestApprovalMovesThroughTheChain(t *testing.T) {
	client := tests.New(t)
	c := curriculumChain(t, client)
	path := "/staff/inbox/" + itoa(c.request.ID)

	client.ActingAs(&c.hod).Post(path+"/approval", url.Values{"comment": {"Looks right."}}).AssertRedirect("/staff/inbox")
	if got := reload(t, client, c.request); got.CurrentStep != 1 || got.Status != models.ApprovalPending || *got.WaitingRoleKey != "dean" {
		t.Fatalf("after the HOD, want it waiting on the Dean, got %+v", got)
	}

	client.ActingAs(&c.dean).Post(path+"/approval", nil).AssertRedirect("/staff/inbox")
	got := reload(t, client, c.request)
	if got.Status != models.ApprovalApproved || got.DecidedAt == nil || got.WaitingRoleKey != nil {
		t.Fatalf("after the Dean, want it approved, got %+v", got)
	}

	client.AssertDatabaseHas("approval_actions", db.Values{"approval_request_id": c.request.ID, "step": 0, "action": "approved", "actor_id": c.hod.ID, "comment": "Looks right."})
	client.AssertDatabaseHas("audit_events", db.Values{"action": "approval.approved", "actor_id": c.dean.ID, "subject_id": c.request.ID})
}

func TestOnlyTheStepsApproverCanDecide(t *testing.T) {
	client := tests.New(t)
	c := curriculumChain(t, client)
	otherHod, _ := staffWith(t, client, "head_of_department", models.ScopeDepartment, new(int64(999999)))
	path := "/staff/inbox/" + itoa(c.request.ID)

	client.ActingAs(&otherHod).Post(path+"/approval", nil).AssertNotFound()
	client.ActingAs(&c.dean).Post(path+"/approval", nil).AssertNotFound()
	client.ActingAs(&c.submitter).Post(path+"/approval", nil).AssertNotFound()
}

func TestSubmittersCannotApproveTheirOwnRequest(t *testing.T) {
	client := tests.New(t)
	c := curriculumChain(t, client)
	department := *c.request.Chain.V[0].ScopeID
	client.Create(factories.RoleAssignment.For("user", c.submitter).For("role", roleNamed(t, client, "head_of_department")), func(a *models.RoleAssignment) {
		a.ScopeType, a.ScopeID = models.ScopeDepartment, &department
	})

	client.ActingAs(&c.submitter).Post("/staff/inbox/"+itoa(c.request.ID)+"/approval", nil).AssertForbidden()
}

func TestOneApproverCannotSignTwoSteps(t *testing.T) {
	client := tests.New(t)
	c := curriculumChain(t, client)
	faculty := *c.request.Chain.V[1].ScopeID
	client.Create(factories.RoleAssignment.For("user", c.hod).For("role", roleNamed(t, client, "dean")), func(a *models.RoleAssignment) {
		a.ScopeType, a.ScopeID = models.ScopeFaculty, &faculty
	})
	path := "/staff/inbox/" + itoa(c.request.ID) + "/approval"

	client.ActingAs(&c.hod).Post(path, nil).AssertRedirect("/staff/inbox")
	client.ActingAs(&c.hod).Post(path, nil).AssertForbidden()
}

func TestReturningNeedsAReasonAndStopsTheChain(t *testing.T) {
	client := tests.New(t)
	c := curriculumChain(t, client)
	path := "/staff/inbox/" + itoa(c.request.ID) + "/return"

	client.ActingAs(&c.hod).Post(path, url.Values{"comment": {""}}).AssertInvalid("comment")
	client.ActingAs(&c.hod).Post(path, url.Values{"comment": {"CSC 301 needs a prerequisite."}}).AssertRedirect("/staff/inbox")

	if got := reload(t, client, c.request); got.Status != models.ApprovalReturned || got.WaitingRoleKey != nil {
		t.Fatalf("want it returned to the submitter, got %+v", got)
	}
	client.ActingAs(&c.hod).Post("/staff/inbox/"+itoa(c.request.ID)+"/approval", nil).AssertForbidden()
}

func TestADelegatesSignatureCountsForThePersonTheyStandIn(t *testing.T) {
	client := tests.New(t)
	c := curriculumChain(t, client)
	department, faculty := *c.request.Chain.V[0].ScopeID, *c.request.Chain.V[1].ScopeID
	delegate := client.Create(factories.User)
	client.Create(factories.RoleAssignment.For("user", delegate).For("role", roleNamed(t, client, "head_of_department")), func(a *models.RoleAssignment) {
		a.ScopeType, a.ScopeID, a.ActingForID = models.ScopeDepartment, &department, &c.hod.ID
	})
	client.Create(factories.RoleAssignment.For("user", c.hod).For("role", roleNamed(t, client, "dean")), func(a *models.RoleAssignment) {
		a.ScopeType, a.ScopeID = models.ScopeFaculty, &faculty
	})
	path := "/staff/inbox/" + itoa(c.request.ID) + "/approval"

	client.ActingAs(&delegate).Post(path, nil).AssertRedirect("/staff/inbox")
	client.AssertDatabaseHas("approval_actions", db.Values{"approval_request_id": c.request.ID, "actor_id": delegate.ID, "acting_for_id": c.hod.ID})

	client.ActingAs(&c.hod).Post(path, nil).AssertForbidden()
}
