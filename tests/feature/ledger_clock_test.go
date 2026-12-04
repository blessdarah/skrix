package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/ledger"
	"app/models"
	"app/tests"
)

func TestLedgerEntriesArePostedAtTheApplicationsTime(t *testing.T) {
	client := tests.New(t)
	payer := client.Create(factories.User)
	at := time.Date(2026, 9, 1, 10, 30, 0, 0, time.UTC)
	client.TravelTo(at)

	for range 2 {
		if _, err := ledger.Record(client.Context(), ledger.Receipt{
			UserID: payer.ID, Amount: 5000, Channel: models.ChannelMTN, Status: models.PaymentSucceeded,
		}); err != nil {
			t.Fatal(err)
		}
	}

	client.AssertDatabaseCount("payments", 2)
	client.AssertDatabaseHas("ledger_entries", db.Values{"user_id": payer.ID, "posted_at": at})
}

func TestNoBroadcastChannelIsOpenToEveryone(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"BROADCAST_CONNECTION": "reverb", "REVERB_APP_ID": "1", "REVERB_APP_KEY": "key", "REVERB_APP_SECRET": "secret",
	}))
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/broadcasting/auth", map[string][]string{
		"channel_name": {"private-example-channel"}, "socket_id": {"1234.5678"},
	}).AssertForbidden()
}
