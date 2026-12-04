package feature_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schedule"

	"app/commands"
	"app/database/factories"
	"app/holds"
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

func TestTheHoldSweepWorksThroughEveryBatchPastAFailure(t *testing.T) {
	client := tests.New(t)
	f := invoicedWithGrace(t, client, 0)
	people := []int64{f.student.ID}
	for range 149 {
		student := client.Create(factories.User)
		if _, err := ledger.Issue(client.Context(), student, f.structure, f.programme.ID, 200, models.CategoryNational, nil); err != nil {
			t.Fatal(err)
		}
		people = append(people, student.ID)
	}
	broken := people[40]
	if _, err := db.Exec(client.Context(), fmt.Sprintf(`
		create function refuse_hold() returns trigger as $$
		begin
			if new.user_id = %d then raise exception 'disk on fire'; end if;
			return new;
		end $$ language plpgsql;
		create trigger refuse_hold before insert on holds for each row execute function refuse_hold();`, broken)); err != nil {
		t.Fatal(err)
	}

	reviewed, err := holds.Sweep(client.Context())
	if err == nil || reviewed != 149 {
		t.Fatalf("sweep reviewed %d (%v), want the other 149 reviewed and the failure reported", reviewed, err)
	}
	if onHold(t, client, broken, models.HoldRegistration) {
		t.Fatal("the person whose hold couldn't be written is on hold")
	}
	if !onHold(t, client, people[149], models.HoldRegistration) {
		t.Fatal("the last person isn't on hold, want the sweep to reach them after the first batch")
	}
}

// servers builds the app's schedule twice over one shared cache, as two
// servers would, counting the runs of payments:check and holding each one
// open until hold is closed.
func servers(started chan<- struct{}, hold <-chan struct{}, runs *atomic.Int32) (*schedule.Schedule, *schedule.Schedule) {
	shared := cache.New(cache.NewMemoryStore(), "")
	build := func() *schedule.Schedule {
		s := schedule.New(schedule.Config{
			Cache:    shared,
			Logger:   slog.New(slog.DiscardHandler),
			Commands: []string{"inspire", "roles:expire", "holds:sweep", "intakes:close", "payments:check"},
			RunCommand: func(_ context.Context, args []string, _ io.Writer) (int, error) {
				if args[0] == "payments:check" && runs.Add(1) == 1 {
					started <- struct{}{}
					<-hold
				}

				return 0, nil
			},
		})
		commands.Schedule(context.Background(), s)

		return s
	}

	return build(), build()
}

func TestTwoServersRunTheMinutesPaymentCheckOnce(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 9, 1, 10, 30, 0, 0, time.UTC))
	started, hold := make(chan struct{}, 2), make(chan struct{})
	close(hold)
	var runs atomic.Int32
	first, second := servers(started, hold, &runs)

	for _, server := range []*schedule.Schedule{first, second} {
		if _, err := server.Run(client.Context(), nil); err != nil {
			t.Fatal(err)
		}
	}

	if n := runs.Load(); n != 1 {
		t.Fatalf("payments:check ran %d times in one minute across two servers, want once", n)
	}
}

func TestAPaymentCheckStillRunningHoldsOffTheNextOne(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 9, 1, 10, 30, 0, 0, time.UTC))
	started, hold := make(chan struct{}, 2), make(chan struct{})
	var runs atomic.Int32
	first, second := servers(started, hold, &runs)

	done := make(chan error)
	go func() {
		_, err := first.Run(client.Context(), nil)
		done <- err
	}()
	<-started
	client.Travel(time.Minute)
	if _, err := second.Run(client.Context(), nil); err != nil {
		t.Fatal(err)
	}
	if n := runs.Load(); n != 1 {
		t.Fatalf("payments:check started %d times while the first was still running, want the next minute held off", n)
	}

	close(hold)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if _, err := second.Run(client.Travel(time.Minute).Context(), nil); err != nil {
		t.Fatal(err)
	}
	if n := runs.Load(); n != 2 {
		t.Fatalf("payments:check ran %d times, want it to run again once the first finished", n)
	}
}

func TestEverySweepThatChangesRecordsTakesBothLocks(t *testing.T) {
	client := tests.New(t)
	var runs atomic.Int32
	server, _ := servers(nil, nil, &runs)
	listed, err := server.List(client.Context(), client.Now())
	if err != nil {
		t.Fatal(err)
	}

	locked := map[string]bool{}
	for _, task := range listed {
		locked[task.Command] = task.OnOneRunner && task.WithoutOverlapping
	}
	for _, command := range []string{"roles:expire", "holds:sweep", "intakes:close", "payments:check"} {
		if !locked[command] {
			t.Errorf("%s isn't locked to one runner without overlapping", command)
		}
	}
}
