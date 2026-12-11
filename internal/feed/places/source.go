package places

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/lucas-codes-git/gta-live/internal/feed"
	"github.com/lucas-codes-git/gta-live/internal/model"
)

type Snapshot[T any] struct {
	Data   T                  `json:"data"`
	Status model.SourceStatus `json:"status"`
}

type Source[T any] struct {
	mu       sync.RWMutex
	snapshot Snapshot[T]
}

func NewSource[T any](name string) *Source[T] {
	return &Source[T]{snapshot: Snapshot[T]{Status: model.SourceStatus{Source: name}}}
}

func (s *Source[T]) Snapshot() Snapshot[T] {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.snapshot
}

func (s *Source[T]) Handler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(s.Snapshot()); err != nil {
		slog.Error("Writing supplemental feed response failed", "error", err)
	}
}

func (s *Source[T]) Poll(ctx context.Context, name string, interval time.Duration, fetch func(context.Context) (T, string, error), logger *slog.Logger) {
	status := model.SourceStatus{Source: name}
	s.mu.Lock()
	s.snapshot.Status = status
	s.mu.Unlock()
	delay := interval
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		status.NextFetch = nil
		s.mu.Lock()
		s.snapshot.Status = status
		s.mu.Unlock()
		data, warning, err := fetch(ctx)
		if ctx.Err() != nil {
			return
		}
		s.mu.Lock()
		if err != nil {
			status.Error = err.Error()
			logger.Error("Supplemental source refresh failed", "source", name, "error", err)
		} else {
			now := time.Now().UTC()
			status.LastSuccess = &now
			status.Error = ""
			status.Warning = warning
			s.snapshot.Data = data
			if warning != "" {
				logger.Warn("Supplemental source incomplete", "source", name, "warning", warning)
			}
		}
		delay = feed.RetryDelay(interval, delay, err)
		next := time.Now().UTC().Add(delay)
		status.NextFetch = &next
		s.snapshot.Status = status
		s.mu.Unlock()
		timer.Reset(delay)
	}
}

func getJSON(ctx context.Context, client *http.Client, url string, result any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("building request: %w", err)
	}
	req.Header.Set("User-Agent", "gta-live-hackathon/0.1")
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("requesting feed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("requesting feed: %w", feed.NewHTTPError(resp))
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20+1))
	if err != nil {
		return fmt.Errorf("reading feed: %w", err)
	}
	if len(body) > 4<<20 {
		return fmt.Errorf("reading feed: exceeded 4 MiB limit")
	}
	if err := json.Unmarshal(body, result); err != nil {
		return fmt.Errorf("decoding feed: %w", err)
	}
	return nil
}
