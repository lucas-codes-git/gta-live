package adsb

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/lucas-codes-git/gta-live/internal/feed"
)

func TestFetchPreservesRetryAfter(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	for _, tt := range []struct {
		name   string
		header string
		want   time.Duration
	}{
		{"seconds", "120", 2 * time.Minute},
		{"HTTP date", now.Add(2 * time.Minute).Format(http.TimeFormat), 2 * time.Minute},
		{"past date", now.Add(-time.Minute).Format(http.TimeFormat), 0},
		{"missing", "", 0},
		{"invalid", "not a date", 0},
		{"negative", "-5", 0},
		{"large duration", "9223372036854775807", time.Duration(1<<63 - 1)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := AdsbClient()
			client.httpClient.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
				return &http.Response{
					Status: "429 Too Many Requests", StatusCode: http.StatusTooManyRequests,
					Header: http.Header{"Retry-After": []string{tt.header}},
					Body:   io.NopCloser(strings.NewReader("")),
				}, nil
			})
			before := time.Now()
			_, err := client.Fetch(context.Background())
			after := time.Now()
			var responseError *feed.HTTPError
			if !errors.As(err, &responseError) || responseError.StatusCode != http.StatusTooManyRequests {
				t.Fatalf("Fetch error = %v, want a wrapped HTTP 429 error", err)
			}
			if tt.name == "HTTP date" {
				retryAt := now.Add(tt.want)
				if responseError.RetryAfter < max(0, retryAt.Sub(after)) ||
					responseError.RetryAfter > max(0, retryAt.Sub(before)) {
					t.Fatalf("Retry-After = %s, does not follow the server deadline %s", responseError.RetryAfter, retryAt)
				}
			} else if responseError.RetryAfter != tt.want {
				t.Fatalf("Retry-After = %s, want %s", responseError.RetryAfter, tt.want)
			}
		})
	}
}

func TestCapturedFeedAltitudeAndObservationTime(t *testing.T) {
	data, err := os.ReadFile("testdata/adsb_sample.json")
	if err != nil {
		t.Fatal(err)
	}
	client := AdsbClient()
	client.httpClient.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(string(data)))}, nil
	})
	aircraft, err := client.Fetch(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	vehicles, _ := Normalize(aircraft)
	first := vehicles[0]
	wantTime := time.UnixMilli(1796828667000).Add(-36049 * time.Millisecond)
	if first.AltitudeFt == nil || *first.AltitudeFt != 1350 || first.AltitudeSource != "geometric" ||
		first.ObservedAt == nil || !first.ObservedAt.Equal(wantTime) {
		t.Fatalf("captured aircraft metadata = %+v", first)
	}
	for _, vehicle := range vehicles {
		if vehicle.ID == "adsb:c08475" {
			if !vehicle.OnGround || vehicle.AltitudeFt != nil {
				t.Fatal("ground report was treated as airborne altitude")
			}
			return
		}
	}
	t.Fatal("captured ground aircraft was not found")
}

func TestFetchRejectsInvalidSnapshots(t *testing.T) {
	for _, tt := range []struct{ name, body, want string }{
		{"missing list", `{}`, "missing aircraft array"},
		{"null list", `{"ac":null}`, "missing aircraft array"},
		{"invalid timestamp", `{"ac":[],"now":1e300}`, "invalid feed timestamp"},
		{"trailing payload", `{"ac":[]} broken`, "decoding aircraft data"},
		{"oversized", strings.Repeat("x", 4<<20+1), "4 MiB"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := AdsbClient()
			client.httpClient.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(tt.body))}, nil
			})
			if _, err := client.Fetch(context.Background()); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Fetch error = %v, want %q", err, tt.want)
			}
		})
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

type trackedBody struct {
	io.Reader
	closed bool
}

func (b *trackedBody) Close() error {
	b.closed = true
	return nil
}

func TestFetch(t *testing.T) {
	tests := []struct {
		name       string
		status     string
		statusCode int
		body       string
		wantErr    string
	}{
		{
			name:       "success",
			status:     "200 OK",
			statusCode: http.StatusOK,
			body:       `{"ac":[{"hex":"c00e64","flight":"CFFLR   ","lat":43.422867,"lon":-80.924590,"track":224.27}]}`,
		},
		{
			name:       "HTTP error",
			status:     "429 Too Many Requests",
			statusCode: http.StatusTooManyRequests,
			body:       `{"ac":[]}`,
			wantErr:    "HTTP 429 Too Many Requests",
		},
		{
			name:       "invalid JSON",
			status:     "200 OK",
			statusCode: http.StatusOK,
			body:       `{"ac":`,
			wantErr:    "decoding aircraft data:",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := &trackedBody{Reader: strings.NewReader(tt.body)}
			client := AdsbClient()
			client.httpClient.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
				return &http.Response{
					Status:     tt.status,
					StatusCode: tt.statusCode,
					Body:       body,
					Header:     make(http.Header),
					Request:    req,
				}, nil
			})

			aircraft, err := client.Fetch(context.Background())
			if !body.closed {
				t.Error("response body was not closed")
			}
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("Fetch() error = %v, want containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Fetch() returned an unexpected error: %v", err)
			}
			if len(aircraft) != 1 || aircraft[0].Hex != "c00e64" {
				t.Fatalf("Fetch() aircraft = %+v, want aircraft c00e64", aircraft)
			}
			if aircraft[0].Track == nil || *aircraft[0].Track != 224.27 {
				t.Errorf("Fetch() track = %v, want 224.27", aircraft[0].Track)
			}
		})
	}
}
