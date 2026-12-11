package places

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestBikeStationsJoinAvailability(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/info":
			_, _ = w.Write([]byte(`{"data":{"stations":[{"station_id":"1","name":[{"language":"en","text":"Station A"}],"lat":43.6,"lon":-79.4},{"station_id":"2","name":[{"language":"en","text":"Missing"}],"lat":43.7,"lon":-79.5}]}}`))
		case "/status":
			_, _ = w.Write([]byte(`{"data":{"stations":[{"station_id":"1","num_vehicles_available":0,"num_docks_available":4,"last_reported":"2026-12-11T18:00:00Z","is_renting":true,"is_returning":false}]}}`))
		default:
			http.Error(w, "unavailable", http.StatusTooManyRequests)
		}

	}))
	defer server.Close()

	stations, warning, err := FetchBikes(context.Background(), server.Client(), server.URL+"/info", server.URL+"/status")
	if err != nil || len(stations) != 1 || warning == "" {
		t.Fatalf("stations=%v warning=%q err=%v", stations, warning, err)
	}
	station := stations[0]
	if station.ID != "1" || *station.Bikes != 0 || *station.Docks != 4 || station.ReportedAt == nil || *station.Returning {
		t.Fatalf("unexpected station: %+v", station)
	}
	_, _, err = FetchBikes(context.Background(), server.Client(), server.URL+"/info", server.URL+"/error")
	if err == nil || !strings.Contains(err.Error(), "429") {
		t.Fatalf("expected upstream rate-limit error, got %v", err)
	}
}

func TestWeatherObservations(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"properties":{"currentConditions":{"station":{"value":{"en":"Airport"}},"timestamp":{"en":"2026-12-11T18:00:00Z"},"condition":{"en":"Cloudy"},"temperature":{"value":{"en":0}},"wind":{"speed":{"value":{"en":12}}}}}}`))
	}))
	defer server.Close()
	observations, _, err := FetchWeather(context.Background(), server.Client(), []string{server.URL})
	if err != nil || len(observations) != 1 {
		t.Fatalf("observations=%v err=%v", observations, err)
	}
	if observations[0].Station != "Airport" || *observations[0].Temperature != 0 || *observations[0].WindKmh != 12 || observations[0].ObservedAt == nil {
		t.Fatalf("unexpected weather: %+v", observations[0])
	}
}

func TestPollRetainsLastGoodOnFailure(t *testing.T) {
	source := NewSource[[]int]("test")
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		calls := 0
		source.Poll(ctx, "test", time.Millisecond, func(context.Context) ([]int, string, error) {
			calls++
			if calls == 1 {
				return []int{42}, "", nil
			}
			return nil, "", errors.New("feed unavailable")
		}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	}()
	defer func() { cancel(); <-done }()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		snapshot := source.Snapshot()
		if snapshot.Status.Error != "" {
			if len(snapshot.Data) != 1 || snapshot.Data[0] != 42 || snapshot.Status.LastSuccess == nil {
				t.Fatalf("last good snapshot lost: %+v", snapshot)
			}
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("poller did not report failure")
}
