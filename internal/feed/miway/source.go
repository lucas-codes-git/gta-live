package miway

import "github.com/lucas-codes-git/gta-live/internal/feed/gtfsrt"

func NewSource() *gtfsrt.Source {
	client := gtfsrt.NewClient("MiWay",
		"https://www.miapp.ca/GTFS_RT/Vehicle/VehiclePositions.pb",
		"https://www.miapp.ca/GTFS/google_transit.zip",
	)
	return gtfsrt.NewSource(client, "miway", "data/gtfs/miway/google_transit.zip")
}
