package ttc

import "github.com/lucas-codes-git/gta-live/internal/feed/gtfsrt"

type Source = gtfsrt.Source

func NewSource() *Source {
	return gtfsrt.NewSource(TtcClient(), "ttc", "data/gtfs/ttc/surfacegtfs.zip")
}
