# Data sources

Official references and connected endpoints, verified on 2026-12-09. The 7-second vehicle polling intervals below are a trial, not guarantees about provider publication cadence or quotas. Provider rate limits remain unverified; failures use automatic backoff. HTTP 429 waits at least one minute, and longer `Retry-After` instructions from live feeds are honoured.

## Aircraft: adsb.lol

- [Provider](https://adsb.lol/)
- Live JSON: `https://api.adsb.lol/v2/point/43.6777/-79.6248/60`
- Authentication: none.
- Coverage: 60 nautical miles around Pearson Airport.
- Normal polling: 7 seconds after completion.
- [Offline fixture](../internal/feed/adsb/testdata/adsb_sample.json)

The response contains an `ac` array. The implementation uses `hex`, `flight`, `lat`, `lon`, `gs`, `track`, `alt_baro`, `alt_geom`, and `seen_pos`, plus the top-level `now` timestamp.

Speed is supplied in knots and converted to km/h. Observation time is `now` (Unix milliseconds) minus `seen_pos` (seconds). Altitude is optional: numeric barometric feet are preferred, geometric feet are the fallback, and `"ground"` is an explicit state rather than numeric zero. Aircraft destinations are not supplied.

## TTC surface vehicles

- [Official catalogue](https://open.toronto.ca/dataset/ttc-bustime-real-time-next-vehicle-arrival-nvas/)
- [BusTime feed index](https://bustime.ttc.ca/gtfsrt/)
- Vehicle positions: `https://bustime.ttc.ca/gtfsrt/vehicles`
- Readable protobuf text: `https://bustime.ttc.ca/gtfsrt/vehicles?debug`
- [Matching surface schedule catalogue](https://open.toronto.ca/dataset/surface-routes-and-schedules-for-bustime/)
- [Static GTFS ZIP](https://ckan0.cf.opendata.inter.prod-toronto.ca/dataset/bd4809dd-e289-4de8-bbde-c5c00dafbf4f/resource/28514055-d011-4ed7-8bb0-97961dfe2b66/download/surfacegtfs.zip)
- Authentication: none.
- Normal polling: 7 seconds after completion.
- Schedule cache: `data/gtfs/ttc/surfacegtfs.zip`.
- [Offline fixture](../internal/feed/gtfsrt/testdata/ttc_vehicle_sample.txt): a feed header and vehicle entity excerpt.

The live feed is GTFS-Realtime protobuf, not JSON. Pair it with the BusTime surface schedule, not an unrelated TTC GTFS archive. Scheduled route types distinguish streetcars and buses; replacement buses may therefore carry a streetcar route's classification. Missing route/trip matches remain unclassified.

The connected feed does not provide subway positions. Trip information and speed can be absent; missing values are not guessed.

Vehicle speed, observation timestamps, and explicit `current_status` values were verified in the live feed on 2026-12-11. Stop status is interpreted using the [GTFS Realtime specification](https://gtfs.org/documentation/realtime/reference/#enum-vehiclestopstatus) and ignored without `current_stop_sequence`; an absent status is not replaced with the protobuf default. TTC previews/details display last-reported movement and stop relation, not confirmed current motion or a traffic-light/stop reason. Observation age is shown separately from browser refresh time; reports older than two minutes are marked as awaiting a newer observation. Faster polling cannot remove upstream observation delays.

## MiWay

- [City of Mississauga developer download](https://www.mississauga.ca/miway-transit/developer-download/)
- Vehicle positions: `https://www.miapp.ca/GTFS_RT/Vehicle/VehiclePositions.pb`
- Static GTFS ZIP: `https://www.miapp.ca/GTFS/google_transit.zip`
- Authentication: none.
- Normal polling: 7 seconds after completion.
- Schedule cache: `data/gtfs/miway/google_transit.zip`.
- [Offline fixture](../internal/feed/gtfsrt/testdata/miway_vehicle_sample.txt): a vehicle entity excerpt.

The vehicle feed is GTFS-Realtime protobuf. Internal vehicle ID, public fleet label, and entity ID can differ: use the vehicle ID for stable identity and display the public label when supplied. Speed is optional.

The City's developer page also links trip updates, alerts, and terms of use. This application consumes only vehicle positions and the static route/trip schedule.

## Bike Share Toronto

- [Bike Share Toronto](https://bikesharetoronto.com/)
- [GBFS discovery](https://toronto.publicbikesystem.net/customer/gbfs/v3.0/gbfs.json), [station information](https://toronto.publicbikesystem.net/customer/gbfs/v3.0/station_information), and [station status](https://toronto.publicbikesystem.net/customer/gbfs/v3.0/station_status).
- Authentication: none. Normal polling: one request to each station endpoint per minute.

The feeds were verified on 2026-12-11. The map shows stations, not moving bicycles. Names and coordinates come from station information; bike/dock counts, operating status and reporting time come from the matching station status. Unmatched or invalid entries are skipped with a warning. Verify Bike Share Toronto's terms before redistribution.

## Current weather

- [Environment and Climate Change Canada city weather](https://eccc-msc.github.io/open-data/msc-data/citypage-weather/readme_citypageweather_en/) (experimental GeoMet API).
- [Toronto](https://api.weather.gc.ca/collections/citypageweather-realtime/items/on-143?f=json) and [Toronto Island](https://api.weather.gc.ca/collections/citypageweather-realtime/items/on-128?f=json) current observations.
- Authentication: none. Normal polling: one request per location every ten minutes.

Verified 2026-12-11. The observation's reported station and time are displayed; city names do not guarantee that the observation station is located in that city. Conditions are observations, not live radar. Data: Environment and Climate Change Canada, under its [Data Services End-use Licence](https://eccc-msc.github.io/open-data/licence/readme_en/).

## Shared transit handling

TTC and MiWay use [internal/feed/gtfsrt](../internal/feed/gtfsrt), with separate source prefixes and schedule caches. `routes.txt` and `trips.txt` supply route names, scheduled mode, and destination headsigns; these are not confirmed live destination changes.

GTFS-Realtime speed is m/s, converted to km/h. Observation age comes from the individual vehicle timestamp. Schedules refresh daily; metadata failures retain usable older metadata with a warning and retry after five minutes. Fixtures are used for offline tests, never as fake live fallback positions.

## GO Transit and UP Express: not connected

- [Metrolinx open data](https://www.metrolinx.com/en/about-us/open-data)
- [API documentation](https://api.openmetrolinx.com/OpenDataAPI/Help/Index/en)
- [Registration](https://api.openmetrolinx.com/OpenDataAPI/Help/Registration/en)
- [GO vehicle-position method](https://api.openmetrolinx.com/OpenDataAPI/Help/Api/en/GET-api-V1-Gtfs-Feed-VehiclePosition)
- [UP vehicle-position method](https://api.openmetrolinx.com/OpenDataAPI/Help/Api/en/GET-api-V1-UP-Gtfs-Feed-VehiclePosition)

API access is free but requires an approved key. The registration page explicitly states that requests are manually processed, can take **up to ten business days**, and should be submitted **only once**. This is not an instant-key signup. Questions can be sent to `OpenData.Program@metrolinx.com`.

The API documentation lists separate GO and UP vehicle-position methods and JSON/XML/protobuf formats. Keys have associated capabilities; verify authorized responses and coverage for both feeds before enabling either integration. Unauthenticated access to the GO JSON vehicle-position endpoint returned HTTP 401 during verification. Documentation examples are not evidence of live vehicle coverage.

There is currently no GO/UP fetcher or supported API-key environment setting. Their controls remain disabled. Keep future keys out of source control, browser code, URLs in logs, and committed fixtures.

## Basemap

The application uses [OpenFreeMap's Liberty style](https://tiles.openfreemap.org/styles/liberty), with OpenFreeMap, OpenMapTiles, and OpenStreetMap attribution. No key is required. Internet access and WebGL are needed to render the basemap; vehicle data and the list load independently of tile completion.
