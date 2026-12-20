package worker

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

type fakeExpirer struct {
	calls atomic.Int32
	err   error

	// block, kalau tidak nil, membuat ExpireBooking menunggu sampai channel ditutup.
	block   chan struct{}
	started chan struct{}

	ctxWasCancelled atomic.Bool
}

func (f *fakeExpirer) ExpireBooking(ctx context.Context) error {
	f.calls.Add(1)

	if f.started != nil {
		select {
		case f.started <- struct{}{}:
		default:
		}
	}

	if f.block != nil {
		<-f.block
	}

	if ctx.Err() != nil {
		f.ctxWasCancelled.Store(true)
	}

	return f.err
}

func startWorker(ctx context.Context, e BookingExpirer, interval time.Duration) <-chan struct{} {
	done := make(chan struct{})

	go func() {
		defer close(done)
		NewBookingExpiryWorker(e, interval).Start(ctx)
	}()

	return done
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()

	deadline := time.Now().Add(2 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestWorker_RunsOnEveryTickAndStopsOnCancel(t *testing.T) {
	expirer := &fakeExpirer{}
	ctx, cancel := context.WithCancel(context.Background())

	done := startWorker(ctx, expirer, 10*time.Millisecond)

	waitFor(t, "at least two ticks", func() bool { return expirer.calls.Load() >= 2 })

	cancel()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("worker did not stop after the context was cancelled")
	}
}

func TestWorker_KeepsRunningAfterAnError(t *testing.T) {
	expirer := &fakeExpirer{err: errors.New("db down")}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	startWorker(ctx, expirer, 10*time.Millisecond)

	waitFor(t, "a second call after the first failure", func() bool { return expirer.calls.Load() >= 2 })
}

func TestWorker_StopsWithoutCallingWhenAlreadyCancelled(t *testing.T) {
	expirer := &fakeExpirer{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	done := startWorker(ctx, expirer, time.Hour)

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("worker did not stop")
	}

	if got := expirer.calls.Load(); got != 0 {
		t.Errorf("ExpireBooking called %d times, want 0", got)
	}
}

// Shutdown yang datang saat pekerjaan sedang berjalan tidak boleh membatalkan pekerjaan
// itu, dan worker baru berhenti setelah pekerjaan tersebut selesai.
func TestWorker_LetsInFlightWorkFinishDuringShutdown(t *testing.T) {
	expirer := &fakeExpirer{
		block:   make(chan struct{}),
		started: make(chan struct{}, 1),
	}
	ctx, cancel := context.WithCancel(context.Background())

	done := startWorker(ctx, expirer, 10*time.Millisecond)

	select {
	case <-expirer.started:
	case <-time.After(2 * time.Second):
		t.Fatal("ExpireBooking was never called")
	}

	cancel() // shutdown dimulai saat ExpireBooking masih berjalan

	select {
	case <-done:
		t.Fatal("worker stopped while ExpireBooking was still running")
	case <-time.After(100 * time.Millisecond):
	}

	close(expirer.block) // pekerjaan selesai

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("worker did not stop after the in-flight work finished")
	}

	if expirer.ctxWasCancelled.Load() {
		t.Error("the context given to ExpireBooking was cancelled by the shutdown")
	}
}
