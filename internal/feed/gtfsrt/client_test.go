package gtfsrt

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/MobilityData/gtfs-realtime-bindings/golang/gtfs"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func testClient() *Client {
	return NewClient("TTC", "https://bustime.ttc.ca/gtfsrt/vehicles", "https://example.test/surfacegtfs.zip")
}

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

type trackedBody struct {
	io.Reader
	closed bool
}

func (b *trackedBody) Close() error { b.closed = true; return nil }

func TestFetch(t *testing.T) {
	sample, err := os.ReadFile("testdata/ttc_vehicle_sample.txt")
	if err != nil {
		t.Fatal(err)
	}
	var captured gtfs.FeedMessage
	if err := prototext.Unmarshal(sample, &captured); err != nil {
		t.Fatal(err)
	}
	valid, err := proto.Marshal(&captured)
	if err != nil {
		t.Fatal(err)
	}
	differential, err := proto.Marshal(&gtfs.FeedMessage{Header: &gtfs.FeedHeader{
		GtfsRealtimeVersion: proto.String("2.0"), Incrementality: gtfs.FeedHeader_DIFFERENTIAL.Enum(),
	}})
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name    string
		status  int
		body    string
		wantErr string
	}{
		{"protobuf", http.StatusOK, string(valid), ""},
		{"HTTP failure", http.StatusTooManyRequests, "", "HTTP 429"},
		{"malformed protobuf", http.StatusOK, "not protobuf", "decoding TTC"},
		{"differential", http.StatusOK, string(differential), "differential"},
		{"oversized", http.StatusOK, strings.Repeat("x", 4<<20+1), "4 MiB"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			body := &trackedBody{Reader: strings.NewReader(tt.body)}
			client := testClient()
			client.httpClient.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
				if req.URL.String() != "https://bustime.ttc.ca/gtfsrt/vehicles" || req.Header.Get("User-Agent") == "" {
					t.Errorf("unexpected request: %s %v", req.URL, req.Header)
				}
				return &http.Response{StatusCode: tt.status, Status: fmt.Sprintf("%d %s", tt.status, http.StatusText(tt.status)), Body: body}, nil
			})
			feed, err := client.Fetch(context.Background())
			if !body.closed {
				t.Error("response body was not closed")
			}
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if feed.GetEntity()[0].GetVehicle().GetVehicle().GetId() != "3640" {
				t.Fatal("vehicle was not decoded")
			}
		})
	}
}

func TestFetchCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	client := testClient()
	client.httpClient.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return nil, req.Context().Err()
	})
	if _, err := client.Fetch(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context cancellation", err)
	}
}
