package gtfsrt

import (
	"math"
	"testing"

	"github.com/MobilityData/gtfs-realtime-bindings/golang/gtfs"
	"google.golang.org/protobuf/proto"
)

func vehicleEntity(id, route, trip string) *gtfs.FeedEntity {
	return &gtfs.FeedEntity{Id: proto.String(id), Vehicle: &gtfs.VehiclePosition{
		Vehicle:  &gtfs.VehicleDescriptor{Id: proto.String(id)},
		Trip:     &gtfs.TripDescriptor{RouteId: proto.String(route), TripId: proto.String(trip)},
		Position: &gtfs.Position{Latitude: proto.Float32(43.68), Longitude: proto.Float32(-79.62)},
	}}
}

func TestNormalizeScheduleAndOptionalFields(t *testing.T) {
	schedule := &Schedule{
		Routes: map[string]Route{"501": {Name: "501 Queen", Kind: "streetcar"}, "52": {Name: "52 Lawrence West", Kind: "bus"}},
		Trips:  map[string]Trip{"trip": {RouteID: "501", Headsign: "East - Queen towards Neville Park"}},
	}
	for _, tt := range []struct {
		name, route, trip, kind, destination string
		metadata                             *Schedule
	}{
		{"streetcar", "501", "trip", "streetcar", "East - Queen towards Neville Park", schedule},
		{"bus", "52", "", "bus", "", schedule},
		{"route from trip", "", "trip", "streetcar", "East - Queen towards Neville Park", schedule},
		{"conflicting live route", "52", "trip", "bus", "", schedule},
		{"unassigned", "", "", "transit", "", schedule},
		{"unmatched", "999", "missing", "transit", "", schedule},
		{"metadata unavailable", "501", "trip", "transit", "", nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			entity := vehicleEntity("3640", tt.route, tt.trip)
			vehicles, stats := Normalize(&gtfs.FeedMessage{Entity: []*gtfs.FeedEntity{entity}}, tt.metadata, "ttc", "TTC")
			if len(vehicles) != 1 || stats != (NormalizationStats{}) {
				t.Fatalf("vehicles = %+v, stats = %+v", vehicles, stats)
			}
			got := vehicles[0]
			if got.ID != "ttc:3640" || got.Source != "ttc" || got.Kind != tt.kind || got.Destination != tt.destination {
				t.Fatalf("unexpected normalized vehicle: %+v", got)
			}
			if got.SpeedKmh != nil || got.TrackDeg != nil || got.ObservedAt != nil {
				t.Fatal("missing values must remain unknown")
			}
		})
	}
}

func TestNormalizeUnitsValidityAndDuplicates(t *testing.T) {
	first := vehicleEntity("bus", "", "")
	first.Vehicle.Position.Speed = proto.Float32(10)
	first.Vehicle.Position.Bearing = proto.Float32(360)
	first.Vehicle.Timestamp = proto.Uint64(1796841854)
	newer := proto.Clone(first).(*gtfs.FeedEntity)
	newer.Vehicle.Timestamp = proto.Uint64(1796841855)
	newer.Vehicle.Position.Speed = proto.Float32(0)
	invalidPosition := vehicleEntity("invalid", "", "")
	invalidPosition.Vehicle.Position.Latitude = proto.Float32(91)
	invalidFields := vehicleEntity("optional", "", "")
	invalidFields.Vehicle.Position.Speed = proto.Float32(-1)
	invalidFields.Vehicle.Position.Bearing = proto.Float32(float32(math.NaN()))
	invalidFields.Vehicle.Timestamp = proto.Uint64(math.MaxUint64)
	missingID := vehicleEntity("", "", "")
	missingPosition := vehicleEntity("missing", "", "")
	missingPosition.Vehicle.Position = nil
	feed := &gtfs.FeedMessage{Entity: []*gtfs.FeedEntity{first, newer, first, invalidPosition, invalidFields, missingID, missingPosition, nil}}
	vehicles, stats := Normalize(feed, nil, "ttc", "TTC")
	if len(vehicles) != 2 || stats.Skipped != 5 || stats.InvalidFields != 3 {
		t.Fatalf("vehicles = %+v, stats = %+v", vehicles, stats)
	}

	bus := vehicles[0]
	if bus.SpeedKmh == nil || *bus.SpeedKmh != 0 || bus.TrackDeg == nil || *bus.TrackDeg != 0 || bus.ObservedAt.Unix() != 1796841855 {
		t.Fatalf("zero values or latest observation were lost: %+v", bus)
	}
	single, _ := Normalize(&gtfs.FeedMessage{Entity: []*gtfs.FeedEntity{first}}, nil, "ttc", "TTC")
	if *single[0].SpeedKmh != 36 {
		t.Fatalf("speed = %v, want 36 km/h", *single[0].SpeedKmh)
	}
	if vehicles[1].SpeedKmh != nil || vehicles[1].TrackDeg != nil || vehicles[1].ObservedAt != nil {
		t.Fatal("invalid optional fields must not enter the API")
	}
}

func TestNormalizeReportedStopStatus(t *testing.T) {
	for _, tt := range []struct {
		name     string
		status   *gtfs.VehiclePosition_VehicleStopStatus
		sequence *uint32
		want     string
		invalid  int
	}{
		{"approaching", gtfs.VehiclePosition_INCOMING_AT.Enum(), proto.Uint32(1), "incoming_at", 0},
		{"at stop", gtfs.VehiclePosition_STOPPED_AT.Enum(), proto.Uint32(1), "stopped_at", 0},
		{"en route", gtfs.VehiclePosition_IN_TRANSIT_TO.Enum(), proto.Uint32(1), "in_transit_to", 0},
		{"missing status is not defaulted", nil, proto.Uint32(1), "", 0},
		{"missing sequence makes status unusable", gtfs.VehiclePosition_STOPPED_AT.Enum(), nil, "", 0},
		{"unknown status", gtfs.VehiclePosition_VehicleStopStatus(99).Enum(), proto.Uint32(1), "", 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			entity := vehicleEntity("3640", "", "")
			entity.Vehicle.CurrentStatus = tt.status
			entity.Vehicle.CurrentStopSequence = tt.sequence
			vehicles, stats := Normalize(&gtfs.FeedMessage{Entity: []*gtfs.FeedEntity{entity}}, nil, "ttc", "TTC")
			if len(vehicles) != 1 || vehicles[0].StopStatus != tt.want || stats.InvalidFields != tt.invalid || stats.Skipped != 0 {
				t.Fatalf("vehicles = %+v, stats = %+v", vehicles, stats)
			}
		})
	}
}
