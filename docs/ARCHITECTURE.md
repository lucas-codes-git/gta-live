# Architecture

## Runtime flow

```text
adsb.lol JSON -----> ADS-B client + normalizer ----+
                                                |
TTC GTFS-RT ------> Shared GTFS client/normalizer -+--> Per-source pollers
MiWay GTFS-RT ----> Shared GTFS client/normalizer -+          |
                       ^                                   v
                       |                         Mutex-protected store
                Static route/trip caches                   |
                                                GET /api/vehicles
                                                GET /api/sources
                                                           |
                                                Svelte + MapLibre
```

The backend serves an embedded single-page frontend and current JSON snapshots. There is no database, WebSocket endpoint, diff protocol, position-history pipeline, or backend viewport subscription.

## Backend

[cmd/server/main.go](../cmd/server/main.go) loads configuration, creates the store and HTTP routes, and starts one cancellable polling goroutine per source. Ctrl+C cancels the pollers and gracefully shuts down HTTP. Live HTTP requests have a 10-second client timeout; initial transit schedule downloads have a separate 90-second timeout.

[feed.Poll](../internal/feed/poll.go) accepts a fetch callback returning vehicles, a warning, and an error. It fetches immediately, then waits after completion:

| Source | Normal interval |
|---|---|
| ADS-B | 20 seconds |
| TTC | 20 seconds |
| MiWay | 20 seconds |

Failures double the retry delay, capped at one minute or the configured interval if longer. HTTP 429 waits at least one minute. Both live HTTP clients preserve `Retry-After` instructions (seconds or an HTTP date); longer server-requested waits override the backoff cap. Missing, invalid, or past instructions do not shorten the normal retry policy. Success restores the normal interval. `nextFetch` is null while fetching and otherwise reflects the actual scheduled retry.

A successful fetch replaces only that source's vehicles. A failed fetch keeps its last-good snapshot, records the error, and does not block the other sources. Vehicles absent from a successful full snapshot are removed. A nonempty feed with no usable positions is an error rather than an empty success.

[state.Store](../internal/state/store.go) protects vehicle and source-status snapshots with `sync.RWMutex`. Snapshot slices are copied; their pointer fields remain shared and must be immutable after publication. Source-mismatched replacements are rejected before mutation.

### Transit metadata

[internal/feed/gtfsrt](../internal/feed/gtfsrt) provides bounded HTTP/protobuf fetching, static GTFS parsing, normalization, and source coordination. The small [TTC](../internal/feed/ttc) and [MiWay](../internal/feed/miway) packages configure endpoints, source IDs, and separate cache paths.

Only `routes.txt` and `trips.txt` are parsed from schedule ZIPs. Cache expiry is based on the file's modification time plus 24 hours, not application restart time. Downloads are parsed before replacing the cache. Refresh failures retain readable cached or in-memory metadata with a warning and retry after five minutes. Without metadata, usable positions still load with unknown mode/headsign.

Vehicle response bodies are limited to 4 MiB; schedule downloads are limited to 128 MiB. GTFS-Realtime differential snapshots are rejected.

## Data contracts

[internal/model/vehicle.go](../internal/model/vehicle.go) is the authoritative JSON model.

| Vehicle fields | Meaning |
|---|---|
| `id`, `source`, `kind`, `label` | Source-prefixed identity, agency, normalized mode, and display name |
| `lat`, `lon` | Geographic position in degrees |
| `speedKmh`, `trackDeg` | Nullable speed and clockwise ground track/bearing; zero is valid |
| `altitudeFt`, `altitudeSource`, `onGround` | Optional aircraft altitude/provenance and explicit ground state |
| `routeId`, `routeName`, `destination` | Optional transit route and scheduled headsign |
| `observedAt` | Optional provider observation timestamp |

Transit IDs use the internal vehicle descriptor ID, not the feed entity ID or public fleet label. Route metadata determines scheduled mode; unmatched routes remain `transit`.

ADS-B speed is converted from knots to km/h; transit speed is converted from m/s. Aircraft observation time is the feed's `now` timestamp in Unix milliseconds minus `seen_pos` seconds. Numeric barometric altitude is preferred over geometric altitude. A ground report is not numeric zero altitude, and altitude is not terrain clearance.

### HTTP API

| Route | Response |
|---|---|
| `GET /` | Embedded frontend assets |
| `GET /api/vehicles` | JSON array of current normalized vehicles |
| `GET /api/sources` | JSON array of source health records |

Both API endpoints send `Cache-Control: no-store`; empty collections serialize as arrays, not null. Source health contains `source`, nullable `lastSuccess` and `nextFetch`, and optional `error`/`warning` strings. Fetch success time is distinct from a vehicle's observation time.

## Frontend

[App.svelte](../web/src/App.svelte) owns API polling, source/type/search filters, selection, and the shared clock. It fetches both APIs together every five seconds after completion, with a ten-second timeout and no overlapping refreshes. Invalid or failed responses preserve the last-good UI data and show an explicit error.

Components in [web/src/components](../web/src/components):

- `VehicleMap.svelte`: MapLibre initialization/cleanup, WebGL vehicle layers, previews, viewport bounds, camera controls, attribution, and stale opacity. HTML markers are retained as a fallback if the graphics layer cannot initialize.
- `VehicleSidebar.svelte`: search, viewport/search results, source warnings, and component composition.
- `LayerControls.svelte`: source switches and TTC subtype controls.
- `FeedStatus.svelte`: browser/source health and refresh countdowns.
- `VehicleDetails.svelte`: selected-vehicle information and recenter action.

[layers.js](../web/src/layers.js) defines agency colours and enabled layer types. [vehicles.js](../web/src/vehicles.js) shares validation, labels, and freshness helpers; [viewport.js](../web/src/viewport.js) handles geographic bounds, including wrapped longitudes.

Search spans enabled layers across the map; without a query, the list follows the viewport and updates after map movement finishes. The list is capped at 100 entries, but vehicle symbols and result counts include all matches. MapLibre renders GeoJSON symbols using source-coloured SVGs rasterized for WebGL, while the list and search provide keyboard selection. The WebGL source updates on vehicle or selection changes and when stale status changes; viewport counts update after pan/zoom instead of on every animation frame. Per-layer viewport counts are calculated before search/visibility filters. Disabling TTC clears all subtype switches; re-enabling it selects the supported types without affecting MiWay.

Selecting or recentering on a vehicle uses zoom 16, approximately a 50 m scale in the GTA. The selected-vehicle panel can follow a vehicle; its ID is stored in browser local storage and restored when the page reloads. While following, the map animates to new coordinates only when the reported position changes, preserving the current zoom between updates. Turning follow off, closing details, or selecting a different vehicle clears the saved follow target. Mobile camera offset keeps the marker above the details sheet. Known observations older than 120 seconds fade to 50% opacity; missing timestamps are not assumed fresh or stale. Markers/list data do not wait for basemap tiles to load.

## Build and configuration

Vite builds static frontend assets into the ignored `web/dist/` directory. [web/embed.go](../web/embed.go) embeds that directory in the Go binary, so run `npm --prefix web run build` before direct Go builds/tests. The Dockerfile enforces this order for container builds. Node.js is only needed for development/builds.

`PORT` is the only runtime environment setting; native runs require an explicitly supplied valid port, while Compose supplies 8080 inside the container. Go does not automatically load `.env`. Feed URLs, polling intervals, and the Pearson query radius are currently configured in code, not environment variables.

Runtime schedule caches live under the working directory's ignored `data/gtfs/` folder. Captured fixtures in [ADS-B testdata](../internal/feed/adsb/testdata) and [GTFS-Realtime testdata](../internal/feed/gtfsrt/testdata) are committed for offline tests; they are not runtime fallback data.

### Container deployment

The [Dockerfile](../Dockerfile) builds Svelte with Node, then embeds those assets in a statically compiled Go binary. The final Alpine image contains the binary and TLS certificates, not Node or the Go toolchain, and runs as an unprivileged user.

[Compose](../compose.yaml) starts one service, publishes its HTTP port on localhost, and mounts a named volume at `/app/data/gtfs`. Host `PORT` defaults to 8080; the container always listens on 8080. [start.sh](../start.sh) builds/starts the service and waits for its HTTP health check. That check uses `/api/sources` to verify server availability, not upstream feed freshness. The image's stop signal is SIGINT to use the application's existing graceful-shutdown path.

[.dockerignore](../.dockerignore) restricts build context to source and dependency manifests. [.gitignore](../.gitignore) excludes local credentials, runtime data, dependencies, and generated output while retaining `.env.example` and test fixtures.
