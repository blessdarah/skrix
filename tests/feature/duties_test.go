package feature_test

import (
	"errors"
	"testing"

	"go.laravel.com/auth"

	"app/access"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestWhoeverEntersARecordCannotApproveIt(t *testing.T) {
	client := tests.New(t)
	clerk := client.Create(factories.User)
	ctx := client.ActingAs(&clerk).Context()

	err := auth.Authorize(ctx, access.MayApprove(access.Duties{EnteredByID: clerk.ID}, nil))
	if !denied(err) {
		t.Fatalf("want a denial for approving your own entry, got %v", err)
	}
}

func TestActingForWhoeverEnteredItDoesNotGetRoundTheRule(t *testing.T) {
	client := tests.New(t)
	lecturer := client.Create(factories.User)
	standIn := client.Create(factories.RoleAssignment, func(a *models.RoleAssignment) { a.ActingForID = &lecturer.ID })

	err := auth.Authorize(client.ActingAs(standIn.User).Context(), access.MayApprove(access.Duties{EnteredByID: lecturer.ID}, &standIn))
	if !denied(err) {
		t.Fatalf("want a denial when acting for the person who entered it, got %v", err)
	}
}

func TestWhoeverApprovesCannotPublish(t *testing.T) {
	client := tests.New(t)
	clerk, hod, registrar := client.Create(factories.User), client.Create(factories.User), client.Create(factories.User)
	record := access.Duties{EnteredByID: clerk.ID, ApprovedByID: &hod.ID}

	if err := auth.Authorize(client.ActingAs(&hod).Context(), access.MayPublish(record, nil)); !denied(err) {
		t.Errorf("want a denial for publishing what you approved, got %v", err)
	}
	if err := auth.Authorize(client.ActingAs(&clerk).Context(), access.MayPublish(record, nil)); !denied(err) {
		t.Errorf("want a denial for publishing what you entered, got %v", err)
	}
	if err := auth.Authorize(client.ActingAs(&registrar).Context(), access.MayPublish(record, nil)); err != nil {
		t.Errorf("a third person should publish, got %v", err)
	}
}

func denied(err error) bool {
	_, ok := errors.AsType[*auth.Denial](err)
	return ok
}
