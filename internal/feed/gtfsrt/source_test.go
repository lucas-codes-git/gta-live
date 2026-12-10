package gtfsrt

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/MobilityData/gtfs-realtime-bindings/golang/gtfs"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"
)

func miwaySample(t *testing.T) *gtfs.FeedMessage {
	t.Helper()
	data, err := os.ReadFile("testdata/miway_vehicle_sample.txt")
	if err != nil {
		t.Fatal(err)
	}
	var entity gtfs.FeedEntity
	if err := prototext.Unmarshal(data, &entity); err != nil {
		t.Fatal(err)
	}
	return &gtfs.FeedMessage{
		Header: &gtfs.FeedHeader{GtfsRealtimeVersion: proto.String("2.0")},
		Entity: []*gtfs.FeedEntity{&entity},
	}
}

func TestSourcesKeepTheirIdentityAndCacheSeparate(t *testing.T) {
	dir := t.TempDir()
	for _, agency := range []struct{ source, name string }{{"ttc", "TTC"}, {"miway", "MiWay"}} {
		client := NewClient(agency.name, "https://example.test/vehicles", "https://example.test/schedule")
		payload, err := proto.Marshal(miwaySample(t))
		if err != nil {
			t.Fatal(err)
		}
		schedule := scheduleArchive(t, map[string]string{
			"routes.txt": "route_id,route_short_name,route_long_name,route_type\n10,10,Bristol,3\n",
			"trips.txt":  "trip_id,route_id,trip_headsign\n30728781,10,City Centre\n",
		})
		scheduleRequests := 0
		transport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
			data := payload
			if req.URL.Path == "/schedule" {
				scheduleRequests++
				data = schedule
			}
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(data))}, nil
		})
		client.httpClient.Transport, client.scheduleClient.Transport = transport, transport
		path := filepath.Join(dir, agency.source, "schedule.zip")
		source := NewSource(client, agency.source, path)
		for range 2 {
			vehicles, warning, err := source.Fetch(context.Background())
			if err != nil || warning != "" || len(vehicles) != 1 {
				t.Fatalf("%s: vehicles=%+v warning=%q error=%v", agency.name, vehicles, warning, err)
			}
			got := vehicles[0]
			if got.ID != agency.source+":2110" || got.Source != agency.source ||
				got.Kind != "bus" || got.Label != "10 Bristol · 1010" ||
				got.Destination != "City Centre" || got.SpeedKmh != nil ||
				got.TrackDeg == nil || *got.TrackDeg != 128 ||
				got.ObservedAt == nil || got.ObservedAt.Unix() != 1796849270 {
				t.Fatalf("%s: unexpected vehicle: %+v", agency.name, got)
			}
		}
		if scheduleRequests != 1 {
			t.Fatalf("%s: reloaded fresh metadata on every fetch", agency.name)
		}
		if _, err := os.Stat(path); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSourceMetadataFailureStillReturnsPositionsAndSchedulesRetry(t *testing.T) {
	client := NewClient("MiWay", "https://example.test/vehicles", "https://example.test/schedule")
	payload, err := proto.Marshal(miwaySample(t))
	if err != nil {
		t.Fatal(err)
	}
	scheduleRequests := 0
	client.scheduleClient.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
		scheduleRequests++
		return &http.Response{StatusCode: http.StatusServiceUnavailable, Status: "503 Service Unavailable", Body: io.NopCloser(strings.NewReader(""))}, nil
	})
	client.httpClient.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(payload))}, nil
	})
	source := NewSource(client, "miway", filepath.Join(t.TempDir(), "schedule.zip"))
	before := time.Now()
	for range 2 {
		vehicles, warning, err := source.Fetch(context.Background())
		if err != nil || len(vehicles) != 1 || !strings.Contains(warning, "MiWay route metadata unavailable") ||
			vehicles[0].ID != "miway:2110" || vehicles[0].Kind != "transit" || vehicles[0].Destination != "" {
			t.Fatalf("vehicles=%+v warning=%q error=%v", vehicles, warning, err)
		}
	}
	if scheduleRequests != 1 || source.nextScheduleCheck.Before(before.Add(5*time.Minute)) ||
		source.nextScheduleCheck.After(time.Now().Add(5*time.Minute)) {
		t.Fatal("metadata failure did not schedule a five-minute retry")
	}
}
