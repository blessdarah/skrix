package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/audit"
	"app/tests"
)

func TestAuditEventsCannotBeChangedOrRemoved(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	if err := audit.System(ctx, audit.Entry{Action: "test.recorded", After: map[string]int{"marks": 14}}); err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(ctx, "savepoint before_tamper"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "update audit_events set action = 'test.tampered' where action = 'test.recorded'"); err == nil {
		t.Error("want the database to refuse an update")
	}
	if _, err := db.Exec(ctx, "rollback to savepoint before_tamper"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "delete from audit_events where action = 'test.recorded'"); err == nil {
		t.Error("want the database to refuse a delete")
	}
}
