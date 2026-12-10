/*
source.go configures MiWay's live bus feed and separate daily schedule cache.
The shared GTFS code handles fetching, decoding, route/trip lookups and vehicle
normalization, just as it does for TTC. No API key is required.
*/
package miway

import "github.com/lucas-codes-git/gta-live/internal/feed/gtfsrt"

func NewSource() *gtfsrt.Source {
	client := gtfsrt.NewClient("MiWay",
		"https://www.miapp.ca/GTFS_RT/Vehicle/VehiclePositions.pb",
		"https://www.miapp.ca/GTFS/google_transit.zip",
	)
	return gtfsrt.NewSource(client, "miway", "data/gtfs/miway/google_transit.zip")
}
