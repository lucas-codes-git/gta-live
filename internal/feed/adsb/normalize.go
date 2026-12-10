package adsb

import (
	"bytes"
	"encoding/json"
	"math"
	"strings"
	"time"

	"github.com/lucas-codes-git/gta-live/internal/model"
)

type NormalizationStats struct {
	Skipped       int
	InvalidFields int
}

func Normalize(aircraft []Aircraft) ([]model.Vehicle, NormalizationStats) {
	vehicles := make([]model.Vehicle, 0, len(aircraft))
	indices := make(map[string]int)
	var stats NormalizationStats

	for _, plane := range aircraft {
		id := strings.TrimSpace(plane.Hex)
		if plane.Lat == nil || plane.Lon == nil {
			stats.Skipped++
			continue
		}
		if id == "" || len(id) > 128 || !finite(*plane.Lat) || !finite(*plane.Lon) ||
			*plane.Lat < -90 || *plane.Lat > 90 || *plane.Lon < -180 || *plane.Lon > 180 {
			stats.Skipped++
			continue
		}
		vehicle := model.Vehicle{
			ID:     "adsb:" + id,
			Source: "adsb",
			Kind:   "plane",
			Label:  strings.TrimSpace(plane.CallSign),
			Lat:    *plane.Lat,
			Lon:    *plane.Lon,
		}
		if plane.SpeedKnots != nil {
			speedKmh := *plane.SpeedKnots * 1.852
			if finite(speedKmh) && speedKmh >= 0 {
				vehicle.SpeedKmh = &speedKmh
			} else {
				stats.InvalidFields++
			}
		}
		if plane.Track != nil {
			if finite(*plane.Track) && *plane.Track >= 0 && *plane.Track <= 360 {
				track := math.Mod(*plane.Track, 360)
				vehicle.TrackDeg = &track
			} else {
				stats.InvalidFields++
			}
		}
		barometric := bytes.TrimSpace(plane.AltitudeBaro)
		if len(barometric) > 0 && !bytes.Equal(barometric, []byte("null")) {
			var altitude float64
			if err := json.Unmarshal(barometric, &altitude); err == nil && finite(altitude) {
				vehicle.AltitudeFt, vehicle.AltitudeSource = &altitude, "barometric"
			} else {
				var state string
				if err := json.Unmarshal(barometric, &state); err == nil && state == "ground" {
					vehicle.OnGround = true
				} else {
					stats.InvalidFields++
				}
			}
		}
		if vehicle.AltitudeFt == nil && !vehicle.OnGround && plane.AltitudeGeom != nil {
			if finite(*plane.AltitudeGeom) {
				vehicle.AltitudeFt, vehicle.AltitudeSource = plane.AltitudeGeom, "geometric"
			} else {
				stats.InvalidFields++
			}
		}
		if plane.SeenPos != nil {
			if plane.SampledAt != nil && finite(*plane.SeenPos) && *plane.SeenPos >= 0 {
				seconds := float64(plane.SampledAt.UnixMilli())/1000 - *plane.SeenPos
				if seconds >= 0 && seconds <= 253402300799 {
					observed := time.UnixMilli(int64(math.Round(seconds * 1000))).UTC()
					vehicle.ObservedAt = &observed
				} else {
					stats.InvalidFields++
				}
			} else {
				stats.InvalidFields++
			}
		}

		if vehicle.Label == "" {
			vehicle.Label = id
		}
		if index, exists := indices[vehicle.ID]; exists {
			previous := vehicles[index].ObservedAt
			if vehicle.ObservedAt != nil && (previous == nil || vehicle.ObservedAt.After(*previous)) {
				vehicles[index] = vehicle
			}
			stats.Skipped++
			continue
		}
		indices[vehicle.ID] = len(vehicles)
		vehicles = append(vehicles, vehicle)
	}
	return vehicles, stats
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
