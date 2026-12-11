/*
poll.go runs the shared refresh loop used by aircraft, TTC and MiWay.
It fetches immediately, then waits between attempts.
Successful fetches replace only that source's vehicles in the shared store;
failures keep the last good positions. It also publishes errors, warnings,
last-success times and next-fetch times, and stops when its context is cancelled.
The supplied fetch function handles the source-specific work.
Failures increase the retry delay up to one minute (or the configured interval
if longer). HTTP 429 waits at least one minute, and a longer Retry-After
instruction takes precedence over the backoff cap. A successful fetch resets it.
*/
package feed

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/lucas-codes-git/gta-live/internal/model"
	"github.com/lucas-codes-git/gta-live/internal/state"
)

type FetchFunc func(context.Context) ([]model.Vehicle, string, error)

// Poll fetches immediately and retains the last successful snapshot on failure.
func Poll(ctx context.Context, source string, interval time.Duration, fetch FetchFunc, store *state.Store, logger *slog.Logger) {
	status := model.SourceStatus{Source: source}
	store.SetSourceStatus(status)
	timer := time.NewTimer(0)
	delay := interval
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		status.NextFetch = nil
		store.SetSourceStatus(status)
		vehicles, warning, err := fetch(ctx)
		if ctx.Err() != nil {
			return
		}
		if err == nil {
			err = store.ReplaceSource(source, vehicles)
		}
		if err != nil {
			status.Error = err.Error()
			logger.Error("Vehicle source refresh failed", "source", source, "error", err)
		} else {
			now := time.Now().UTC()
			status.LastSuccess = &now
			status.Error = ""
			status.Warning = warning
			logger.Info("Vehicle source refreshed", "source", source, "vehicles", len(vehicles))
			if warning != "" {
				logger.Warn("Vehicle source incomplete", "source", source, "warning", warning)
			}
		}
		delay = nextDelay(interval, delay, err)
		nextFetch := time.Now().UTC().Add(delay)
		status.NextFetch = &nextFetch
		store.SetSourceStatus(status)
		timer.Reset(delay)
	}
}

func nextDelay(interval, previous time.Duration, err error) time.Duration {
	if err == nil {
		return interval
	}

	limit := max(interval, time.Minute)
	delay := limit
	if previous < limit/2 {
		delay = previous * 2
	}
	var responseError *HTTPError
	if errors.As(err, &responseError) {
		if responseError.StatusCode == http.StatusTooManyRequests {
			delay = max(delay, time.Minute)
		}
		delay = max(delay, responseError.RetryAfter)
	}
	return delay
}

// RetryDelay applies the shared polling and Retry-After policy to other feeds.
func RetryDelay(interval, previous time.Duration, err error) time.Duration {
	return nextDelay(interval, previous, err)
}
