/*
source.go configures the TTC feed using the shared GTFS source coordinator.
It supplies TTC's client, source ID and separate schedule-cache path.
The shared coordinator loads metadata, fetches and normalizes positions, and
returns vehicles with warnings or errors. poll.go controls when it runs and
stores its results; this file does not start its own polling loop.
*/
package ttc

import "github.com/lucas-codes-git/gta-live/internal/feed/gtfsrt"

type Source = gtfsrt.Source

func NewSource() *Source {
	return gtfsrt.NewSource(TtcClient(), "ttc", "data/gtfs/ttc/surfacegtfs.zip")
}
