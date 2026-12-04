package feature_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/schedule"

	"app/commands"
	"app/database/factories"
	"app/ledger"
	"app/mobilemoney"
	"app/models"
	"app/payments"
	"app/services"
	"app/tests"
)

// unanswered never hears back from the payer, and can't reach the provider
// at all for one payment.
type unanswered struct{ broken int64 }

func (unanswered) Request(context.Context, mobilemoney.Prompt) (string, error) { return "REF", nil }

func (g unanswered) Status(_ context.Context, payment models.Payment) (mobilemoney.Outcome, error) {
	if payment.ID == g.broken {
		return mobilemoney.Outcome{}, errors.New("provider timed out")
	}

	return mobilemoney.Outcome{Status: models.PaymentPending}, nil
}

func TestThePaymentSweepWorksThroughEveryBatchPastAFailure(t *testing.T) {
	client := tests.New(t)
	payer := client.Create(factories.User)
	var ids []int64
	for range 150 {
		payment, err := ledger.Record(client.Context(), ledger.Receipt{UserID: payer.ID, Amount: 5000, Channel: models.ChannelMTN})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, payment.ID)
	}
	services.From(client.Context()).Payments = unanswered{broken: ids[40]}
	client.Travel(6 * time.Minute)

	expired, err := payments.Sweep(client.Context())
	if err == nil || expired != 149 {
		t.Fatalf("sweep expired %d (%v), want the other 149 expired and the failure reported", expired, err)
	}
	client.AssertDatabaseCount("payments", 150)
	stuck := paymentNumbered(t, client.Context(), ids[40])
	if stuck.Status != models.PaymentPending {
		t.Fatalf("the payment the provider couldn't answer for is %s, want it left pending for the next run", stuck.Status)
	}
	if last := paymentNumbered(t, client.Context(), ids[149]); last.Status != models.PaymentExpired {
		t.Fatalf("the last payment is %s, want it expired after the first batch", last.Status)
	}
}

func paymentNumbered(t *testing.T, ctx context.Context, id int64) models.Payment {
	t.Helper()

	payment, err := model.Find[models.Payment](ctx, id)
	if err != nil {
		t.Fatal(err)
	}

	return payment
}

func TestSweepsThatChangeRecordsRunOnOneServerAtATime(t *testing.T) {
	s := schedule.New(schedule.Config{})
	commands.Schedule(context.Background(), s)
	changing := []string{"roles:expire", "holds:sweep", "intakes:close", "payments:check"}
	for _, task := range s.Tasks() {
		if slices.Contains(changing, task.Command) && !task.OnOneRunner {
			t.Errorf("%s runs on every server, want it on one runner", task.Command)
		}
	}
}
