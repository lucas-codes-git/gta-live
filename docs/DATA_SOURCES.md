# Data sources

Live data is fetched by the Go backend and kept as the latest snapshot in memory. New data replaces the previous snapshot; failed requests keep the last good data. There is no database or saved position history.

## Aircraft: adsb.lol

- Endpoint: `https://api.adsb.lol/v2/point/43.6777/-79.6248/60`

Aircraft positions come directly from the API and cover 60 nautical miles around Pearson. Nothing is saved to disk.

## TTC

- Vehicle positions: `https://bustime.ttc.ca/gtfsrt/vehicles`
- Schedule ZIP: `https://ckan0.cf.opendata.inter.prod-toronto.ca/dataset/bd4809dd-e289-4de8-bbde-c5c00dafbf4f/resource/28514055-d011-4ed7-8bb0-97961dfe2b66/download/surfacegtfs.zip`
- Saved schedule: `data/gtfs/ttc/surfacegtfs.zip`

Positions come directly from the live feed. The schedule is a separate ZIP, used to look up route names, bus/streetcar types, and scheduled destinations. It does not provide or predict vehicle positions.

## MiWay

- Vehicle positions: `https://www.miapp.ca/GTFS_RT/Vehicle/VehiclePositions.pb`
- Schedule ZIP: `https://www.miapp.ca/GTFS/google_transit.zip`
- Saved schedule: `data/gtfs/miway/google_transit.zip`

Positions come directly from the live feed. The separate schedule ZIP adds route names, vehicle types, and scheduled destinations, just like TTC.

## Schedule storage

Both schedule ZIPs are cached on disk and refreshed daily, so they don't need to be downloaded with every vehicle update. The route and trip files inside are read into memory for quick lookups. Docker keeps the cached ZIPs in its named volume at `/app/data/gtfs`, so they survive container restarts.

## Bike Share Toronto

- Station information: `https://toronto.publicbikesystem.net/customer/gbfs/v3.0/station_information`
- Station status: `https://toronto.publicbikesystem.net/customer/gbfs/v3.0/station_status`

Names and locations are matched with available bike/dock counts using the station ID. The combined station data stays in memory and refreshes every minute. Nothing is saved to disk.

## Current weather

- Toronto / Pearson: `https://api.weather.gc.ca/collections/citypageweather-realtime/items/on-143?f=json`
- Toronto Island / Billy Bishop: `https://api.weather.gc.ca/collections/citypageweather-realtime/items/on-128?f=json`

Current observations come directly from the API and stay in memory. They refresh every ten minutes; nothing is saved to disk.

Weather data is from Environment and Climate Change Canada under its [Data Services End-use Licence](https://eccc-msc.github.io/open-data/licence/readme_en/).

## GO Transit and UP Express: not connected

Waiting on api key from metrolinx :/

## Basemap

- Map style: `https://tiles.openfreemap.org/styles/liberty`

The browser loads the style and map tiles directly from OpenFreeMap. The backend does not store them.
