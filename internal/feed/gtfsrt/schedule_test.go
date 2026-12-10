package gtfsrt

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func scheduleArchive(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var data bytes.Buffer
	writer := zip.NewWriter(&data)
	for name, content := range files {
		file, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(file, content); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return data.Bytes()
}

func validScheduleFiles() map[string]string {
	return map[string]string{
		"routes.txt": "\ufeffroute_type,route_long_name,route_id,route_short_name\n0,\"Queen, East\",501,501\n3,Lawrence West,52,52\n1,Unknown mode,other,X\n",
		"trips.txt":  "trip_id,route_id,trip_headsign\ntrip,501,\"East - Queen, towards Neville Park\"\n",
	}
}

func TestReadSchedule(t *testing.T) {
	for _, tt := range []struct{ name, file, content, wantErr string }{
		{"valid", "", "", ""},
		{"missing column", "routes.txt", "route_id,route_type\n52,3\n", "missing column"},
		{"short row", "trips.txt", "trip_id,route_id,trip_headsign\ntrip,501\n", "wrong number of fields"},
		{"missing routes", "routes.txt", "", "missing routes.txt"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			files := validScheduleFiles()
			if tt.file != "" {
				if tt.content == "" {
					delete(files, tt.file)
				} else {
					files[tt.file] = tt.content
				}
			}
			path := filepath.Join(t.TempDir(), "surface.zip")
			if err := os.WriteFile(path, scheduleArchive(t, files), 0600); err != nil {
				t.Fatal(err)
			}
			schedule, err := readSchedule(context.Background(), path)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if schedule.Routes["501"].Kind != "streetcar" || schedule.Routes["52"].Kind != "bus" ||
				schedule.Routes["other"].Kind != "transit" || schedule.Routes["501"].Name != "501 Queen, East" ||
				schedule.Trips["trip"].Headsign != "East - Queen, towards Neville Park" {
				t.Fatalf("schedule = %+v", schedule)
			}
		})
	}
}

func TestScheduleCache(t *testing.T) {
	valid := scheduleArchive(t, validScheduleFiles())
	for _, tt := range []struct {
		name                          string
		cached                        []byte
		stale, fail, warning, wantErr bool
		age                           time.Duration
		requests                      int
	}{
		{name: "initial download", requests: 1},
		{name: "fresh cache", cached: valid},
		{name: "near expiry cache", cached: valid, age: 23 * time.Hour},
		{name: "daily refresh", cached: valid, stale: true, requests: 1},
		{name: "stale cache fallback", cached: valid, stale: true, fail: true, warning: true, requests: 1},
		{name: "corrupt cache recovery", cached: []byte("broken"), warning: true, requests: 1},
		{name: "unavailable without cache", fail: true, wantErr: true, requests: 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "surface.zip")
			if tt.cached != nil {
				if err := os.WriteFile(path, tt.cached, 0600); err != nil {
					t.Fatal(err)
				}
				if tt.stale {
					old := time.Now().Add(-25 * time.Hour)
					if err := os.Chtimes(path, old, old); err != nil {
						t.Fatal(err)
					}
				}
				if tt.age > 0 {
					old := time.Now().Add(-tt.age)
					if err := os.Chtimes(path, old, old); err != nil {
						t.Fatal(err)
					}
				}
			}
			requests := 0
			client := testClient()
			client.scheduleClient.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
				requests++
				code, body := 200, valid
				if tt.fail {
					code, body = 503, []byte("unavailable")
				}
				return &http.Response{StatusCode: code, Status: http.StatusText(code), Body: io.NopCloser(bytes.NewReader(body))}, nil
			})
			schedule, warning, err := client.LoadSchedule(context.Background(), path)
			if (err != nil) != tt.wantErr || (warning != "") != tt.warning || requests != tt.requests {
				t.Fatalf("error=%v warning=%q requests=%d", err, warning, requests)
			}
			if !tt.wantErr && (schedule == nil || schedule.Routes["501"].Kind != "streetcar") {
				t.Fatal("missing usable schedule")
			}
			if tt.age > 0 && (time.Until(schedule.refreshAt) <= 0 || time.Until(schedule.refreshAt) > 2*time.Hour) {
				t.Fatal("loading a cached schedule incorrectly restarted its 24-hour lifetime")
			}
			if tt.stale && tt.fail {
				data, err := os.ReadFile(path)
				if err != nil || !bytes.Equal(data, valid) {
					t.Fatal("failed refresh destroyed cache")
				}
			}
		})
	}
}
