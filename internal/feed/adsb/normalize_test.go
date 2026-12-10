package adsb

import (
	"encoding/json"
	"math"
	"testing"
	"time"
)

func TestNormalizeAltitude(t *testing.T) {
	for _, tt := range []struct {
		name, fields, source string
		altitude             float64
		present, ground      bool
		invalid              int
	}{
		{"barometric preferred", `,"alt_baro":12000,"alt_geom":11800`, "barometric", 12000, true, false, 0},
		{"geometric fallback", `,"alt_geom":1350`, "geometric", 1350, true, false, 0},
		{"ground is not zero altitude", `,"alt_baro":"ground","alt_geom":500`, "", 0, false, true, 0},
		{"zero altitude", `,"alt_baro":0`, "barometric", 0, true, false, 0},
		{"below sea level", `,"alt_baro":-150`, "barometric", -150, true, false, 0},
		{"missing altitude", ``, "", 0, false, false, 0},
		{"null fallback", `,"alt_baro":null,"alt_geom":4000`, "geometric", 4000, true, false, 0},
		{"invalid fallback warns", `,"alt_baro":"unknown","alt_geom":4000`, "geometric", 4000, true, false, 1},
		{"invalid optional field", `,"alt_baro":{}`, "", 0, false, false, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var aircraft []Aircraft
			if err := json.Unmarshal([]byte(`[{"hex":"abc123","lat":43.68,"lon":-79.62`+tt.fields+`}]`), &aircraft); err != nil {
				t.Fatal(err)
			}
			vehicles, stats := Normalize(aircraft)
			if len(vehicles) != 1 || stats.InvalidFields != tt.invalid {
				t.Fatalf("vehicles=%+v stats=%+v", vehicles, stats)
			}
			got := vehicles[0]
			if (got.AltitudeFt != nil) != tt.present || (got.AltitudeFt != nil && *got.AltitudeFt != tt.altitude) ||
				got.OnGround != tt.ground || got.AltitudeSource != tt.source {
				t.Fatalf("unexpected altitude: %+v", got)
			}
		})
	}
}

func TestNormalizeObservationValidationAndDuplicates(t *testing.T) {
	sampled := time.Date(2026, 12, 9, 20, 0, 0, 0, time.UTC)
	lat, lon, older, newer := 43.68, -79.62, 40.25, 3.5
	bad := -1.0
	bearing := 361.0
	first := Aircraft{Hex: "abc123", Lat: &lat, Lon: &lon, SeenPos: &older, SampledAt: &sampled}
	second := first
	second.SeenPos = &newer
	invalidFields := Aircraft{Hex: "optional", Lat: &lat, Lon: &lon, SeenPos: &bad, SpeedKnots: &bad, Track: &bearing, AltitudeBaro: json.RawMessage(`"bad"`), SampledAt: &sampled}
	invalidLat := math.NaN()
	vehicles, stats := Normalize([]Aircraft{first, second, first, invalidFields, {Hex: "bad", Lat: &invalidLat, Lon: &lon}, {Lat: &lat, Lon: &lon}})
	if len(vehicles) != 2 || stats.Skipped != 4 || stats.InvalidFields != 4 {
		t.Fatalf("vehicles=%+v stats=%+v", vehicles, stats)
	}
	if got := vehicles[0].ObservedAt; got == nil || !got.Equal(sampled.Add(-3500*time.Millisecond)) {
		t.Fatalf("latest position observation time = %v", got)
	}
	if vehicles[1].SpeedKmh != nil || vehicles[1].TrackDeg != nil || vehicles[1].ObservedAt != nil {
		t.Fatal("invalid optional metadata reached the API")
	}
}

func TestNormalizeTrack(t *testing.T) {
	tests := []struct {
		name string
		data string
		want string
	}{
		{"missing", ``, `null`},
		{"null", `,"track":null`, `null`},
		{"north", `,"track":0`, `0`},
		{"southwest", `,"track":224.27`, `224.27`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var aircraft []Aircraft
			err := json.Unmarshal([]byte(`[{"hex":"abc123","lat":43.68,"lon":-79.62`+tt.data+`}]`), &aircraft)
			if err != nil {
				t.Fatal(err)
			}
			vehicles, _ := Normalize(aircraft)
			if len(vehicles) != 1 {
				t.Fatalf("Normalize() returned %d vehicles, want 1", len(vehicles))
			}
			data, err := json.Marshal(vehicles[0])
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(data, &fields); err != nil {
				t.Fatal(err)
			}
			if got := string(fields["trackDeg"]); got != tt.want {
				t.Errorf("API trackDeg = %s, want %s", got, tt.want)
			}
		})
	}
}
