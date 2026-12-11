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

// Poll keeps the last good snapshot when a fetch fails.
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

func RetryDelay(interval, previous time.Duration, err error) time.Duration {
	return nextDelay(interval, previous, err)
}
