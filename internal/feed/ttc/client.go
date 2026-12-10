package ttc

import "github.com/lucas-codes-git/gta-live/internal/feed/gtfsrt"

const vehicleURL = "https://bustime.ttc.ca/gtfsrt/vehicles"
const scheduleURL = "https://ckan0.cf.opendata.inter.prod-toronto.ca/dataset/bd4809dd-e289-4de8-bbde-c5c00dafbf4f/resource/28514055-d011-4ed7-8bb0-97961dfe2b66/download/surfacegtfs.zip"

type Client = gtfsrt.Client

func TtcClient() *Client {
	return gtfsrt.NewClient("TTC", vehicleURL, scheduleURL)
}
