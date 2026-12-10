package feed

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lucas-codes-git/gta-live/internal/model"
	"github.com/lucas-codes-git/gta-live/internal/state"
)

func eventually(t *testing.T, check func() bool) {
	t.Helper()
	deadline := time.NewTimer(2 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for {
		if check() {
			return
		}

		select {
		case <-deadline.C:
			t.Fatal("poller did not reach expected state")
		case <-ticker.C:
		}
	}
}

func TestRetryDelayBacksOffCapsAndResets(t *testing.T) {
	interval := 5 * time.Second
	delay := interval
	for _, want := range []time.Duration{10 * time.Second, 20 * time.Second, 40 * time.Second, time.Minute, time.Minute} {
		delay = nextDelay(interval, delay, errors.New("source offline"))
		if delay != want {
			t.Fatalf("retry delay = %s, want %s", delay, want)
		}
	}
	if got := nextDelay(interval, delay, nil); got != interval {
		t.Fatalf("successful fetch did not restore normal interval: %s", got)
	}
	if got := nextDelay(time.Hour, time.Hour, errors.New("source offline")); got != time.Hour {
		t.Fatalf("backoff shortened a longer configured interval: %s", got)
	}
}

func TestPollPreservesOtherSourcesAndRecovers(t *testing.T) {
	var store state.Store
	if err := store.ReplaceSource("adsb", []model.Vehicle{{ID: "adsb:plane", Source: "adsb"}}); err != nil {
		t.Fatal(err)
	}
	var phase atomic.Int32
	fetch := func(context.Context) ([]model.Vehicle, string, error) {
		switch phase.Load() {
		case 0:
			return []model.Vehicle{{ID: "ttc:bus", Source: "ttc"}}, "metadata notice", nil
		case 1:
			return nil, "", errors.New("source offline")
		default:
			return []model.Vehicle{}, "", nil
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		Poll(ctx, "ttc", time.Millisecond, fetch, &store, slog.New(slog.NewTextHandler(io.Discard, nil)))
	}()
	defer func() { cancel(); <-done }()
	eventually(t, func() bool {
		statuses := store.SourceStatuses()
		return len(statuses) == 1 && statuses[0].LastSuccess != nil && len(store.Snapshot()) == 2
	})
	phase.Store(1)
	eventually(t, func() bool { return store.SourceStatuses()[0].Error != "" })
	if len(store.Snapshot()) != 2 || store.SourceStatuses()[0].LastSuccess == nil {
		t.Fatal("failure lost the previous snapshot or success time")
	}
	phase.Store(2)
	eventually(t, func() bool { return store.SourceStatuses()[0].Error == "" && len(store.Snapshot()) == 1 })
	if store.Snapshot()[0].Source != "adsb" || store.SourceStatuses()[0].Warning != "" {
		t.Fatal("recovery damaged aircraft or retained an old warning")
	}
}

func TestPollCancelsInFlightFetch(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started, done := make(chan struct{}), make(chan struct{})
	var store state.Store
	go func() {
		defer close(done)
		Poll(ctx, "ttc", time.Hour, func(ctx context.Context) ([]model.Vehicle, string, error) {
			close(started)
			<-ctx.Done()
			return nil, "", ctx.Err()
		}, &store, slog.New(slog.NewTextHandler(io.Discard, nil)))
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("fetch did not start")
	}
	if status := store.SourceStatuses()[0]; status.NextFetch != nil {
		t.Fatal("in-flight fetch advertised a future fetch time")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("fetch did not stop on cancellation")
	}
}

func TestPollPublishesNextFetchAfterSuccessAndFailure(t *testing.T) {
	for _, tt := range []struct {
		name      string
		fetchErr  error
		wantDelay time.Duration
	}{
		{"success", nil, 5 * time.Second},
		{"failure", errors.New("source offline"), 10 * time.Second},
		{"rate limited", fmt.Errorf("requesting data: %w", &HTTPError{StatusCode: http.StatusTooManyRequests}), time.Minute},
		{"longer server cooldown", &HTTPError{StatusCode: http.StatusTooManyRequests, RetryAfter: 2 * time.Minute}, 2 * time.Minute},
		{"shorter server cooldown", &HTTPError{StatusCode: http.StatusTooManyRequests, RetryAfter: time.Second}, time.Minute},
		{"unavailable with cooldown", &HTTPError{StatusCode: http.StatusServiceUnavailable, RetryAfter: 2 * time.Minute}, 2 * time.Minute},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var store state.Store
			ctx, cancel := context.WithCancel(context.Background())
			done := make(chan struct{})
			start := time.Now()
			interval := 5 * time.Second
			go func() {
				defer close(done)
				Poll(ctx, "ttc", interval, func(context.Context) ([]model.Vehicle, string, error) {
					return nil, "", tt.fetchErr
				}, &store, slog.New(slog.NewTextHandler(io.Discard, nil)))
			}()
			defer func() { cancel(); <-done }()
			eventually(t, func() bool {
				statuses := store.SourceStatuses()
				return len(statuses) == 1 && statuses[0].NextFetch != nil
			})
			status := store.SourceStatuses()[0]
			if status.NextFetch.Before(start.Add(tt.wantDelay)) || status.NextFetch.After(time.Now().Add(tt.wantDelay)) {
				t.Fatalf("next fetch does not follow the configured interval: %v", status.NextFetch)
			}
			if (status.Error != "") != (tt.fetchErr != nil) {
				t.Fatalf("unexpected fetch error: %q", status.Error)
			}
		})
	}
}
