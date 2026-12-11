package gtfsrt

import (
	"math"
	"strings"
	"time"

	"github.com/MobilityData/gtfs-realtime-bindings/golang/gtfs"
	"github.com/lucas-codes-git/gta-live/internal/model"
)

type NormalizationStats struct {
	Skipped       int
	InvalidFields int
}

// Normalize uses schedule metadata when available; unmatched vehicles remain unclassified.
func Normalize(feed *gtfs.FeedMessage, schedule *Schedule, source, name string) ([]model.Vehicle, NormalizationStats) {
	vehicles := make([]model.Vehicle, 0, len(feed.GetEntity()))
	indices := make(map[string]int)
	var stats NormalizationStats
	for _, entity := range feed.GetEntity() {
		raw := entity.GetVehicle()
		if raw == nil || entity.GetIsDeleted() {
			continue
		}
		position := raw.GetPosition()
		id := strings.TrimSpace(raw.GetVehicle().GetId())
		if id == "" || len(id) > 128 || position == nil || position.Latitude == nil || position.Longitude == nil {
			stats.Skipped++
			continue
		}
		lat, lon := float64(position.GetLatitude()), float64(position.GetLongitude())
		if !finite(lat) || !finite(lon) || lat < -90 || lat > 90 || lon < -180 || lon > 180 {
			stats.Skipped++
			continue
		}
		displayID := cleanText(raw.GetVehicle().GetLabel())
		if displayID == "" {
			displayID = id
		}
		vehicle := model.Vehicle{
			ID: source + ":" + id, Source: source, Kind: "transit",
			Label: name + " " + displayID, Lat: lat, Lon: lon,
			RouteID: cleanText(raw.GetTrip().GetRouteId()),
		}
		if schedule != nil {
			trip, matched := schedule.Trips[raw.GetTrip().GetTripId()]
			if vehicle.RouteID == "" && matched {
				vehicle.RouteID = trip.RouteID
			}
			if matched && trip.RouteID == vehicle.RouteID {
				vehicle.Destination = trip.Headsign
			}
			if route, ok := schedule.Routes[vehicle.RouteID]; ok {
				vehicle.Kind = route.Kind
				vehicle.RouteName = route.Name
			}
		}
		if vehicle.RouteName != "" {
			vehicle.Label = vehicle.RouteName + " · " + displayID
		} else if vehicle.RouteID != "" {
			vehicle.Label = name + " route " + vehicle.RouteID + " · " + displayID
		}
		if position.Speed != nil {
			speed := float64(position.GetSpeed()) * 3.6
			if finite(speed) && speed >= 0 {
				vehicle.SpeedKmh = &speed
			} else {
				stats.InvalidFields++
			}
		}
		if position.Bearing != nil {
			bearing := float64(position.GetBearing())
			if finite(bearing) && bearing >= 0 && bearing <= 360 {
				bearing = math.Mod(bearing, 360)
				vehicle.TrackDeg = &bearing
			} else {
				stats.InvalidFields++
			}
		}
		if timestamp := raw.GetTimestamp(); timestamp > 0 && timestamp <= 253402300799 {
			observed := time.Unix(int64(timestamp), 0).UTC()
			vehicle.ObservedAt = &observed
		} else if raw.Timestamp != nil {
			stats.InvalidFields++
		}
		if raw.CurrentStatus != nil && raw.CurrentStopSequence != nil {
			switch raw.GetCurrentStatus() {
			case gtfs.VehiclePosition_INCOMING_AT:
				vehicle.StopStatus = "incoming_at"
			case gtfs.VehiclePosition_STOPPED_AT:
				vehicle.StopStatus = "stopped_at"
			case gtfs.VehiclePosition_IN_TRANSIT_TO:
				vehicle.StopStatus = "in_transit_to"
			default:
				stats.InvalidFields++
			}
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
