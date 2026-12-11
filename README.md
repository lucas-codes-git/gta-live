# GTA Live

A live map of aircraft, TTC buses and streetcars, and MiWay buses across the Greater Toronto Area. Built with Go, Svelte 5, and MapLibre GL JS.

## Getting started

### Docker

Requires Docker with a current Compose plugin (included with Docker Desktop).

Start Docker Desktop or the Docker daemon, then run from the project root. If switching from a native Go run, stop that process with Ctrl+C first to free port 8080 and avoid duplicate feed requests.

**Start:**

```sh
./start.sh
```

Open **http://localhost:8080**. The script builds the frontend and Go app into one image, starts it in the background, and waits for HTTP health before reporting success. No local Go, Node.js, or npm installation is required.

```sh
docker compose logs -f app  # View logs
PORT=8090 ./start.sh         # Use a different host port
```

**Stop:**

```sh
docker compose down
```

Ctrl+C exits log-following but does not stop the detached container; use the stop command above.

The service is published on localhost only. A named Docker volume preserves schedule caches across rebuilds/restarts; `docker compose down` does not delete it. HTTP health does not guarantee that every upstream feed is available. Run `./start.sh` again after code changes to rebuild.

### Without Docker

Requires Go 1.27, Node.js 22.12+ or a supported newer release, and npm.

```sh
npm --prefix web ci
npm --prefix web run build
PORT=8080 go run ./cmd/server
```

Open **http://localhost:8080**. Stop with **Ctrl+C**. To use another port, run `PORT=8090 go run ./cmd/server`.

The connected feeds need no API keys. Internet access is required for live data, map tiles, and initial transit schedule downloads; map rendering requires WebGL. Each transit source's first schedule download can take up to 90 seconds without blocking the other sources or the website. Run only one backend instance to avoid multiplying upstream requests.

## Features

- Independent aircraft, TTC, and MiWay layers with viewport counts and TTC subtype filters.
- Search by callsign, identifier, route, or destination across enabled layers.
- Hover previews and selectable details with speed, scheduled transit headsigns, aircraft altitude, and observation age where available.
- TTC previews and details distinguish last-reported movement and transit-stop status from current movement. Observation age is prominent; reports older than two minutes explicitly await a newer observation. Zero speed does not identify a red light or other stop reason.
- MapLibre renders individual vehicle icons using WebGL for better performance at wide zoom levels. Use the vehicle list or search for keyboard selection.
- WebSocket notifications deliver new snapshots promptly; map symbols animate between reported positions without predicting future movement.
- A selected vehicle shows a short trail matching its icon colour and ending at its displayed position, never ahead of the icon; straight segments are not an exact route.
- Optional Bike Share Toronto stations show available bikes and docks, and current weather observations are shown for Pearson and Billy Bishop.
- Quick map controls center on Pearson (YYZ) and Billy Bishop (YTZ).
- Selecting a vehicle zooms to approximately a 50 m map scale.
- Follow a selected vehicle with smooth position updates; minimize its details without stopping follow. The followed vehicle is restored after a browser refresh.
- Per-source health and refresh countdowns, automatic retries, and retained last-good positions on failure.
- Responsive layout, keyboard access, and reduced-motion support. Command/Ctrl+K focuses search; Escape closes details.

Normal backend polling is every 7 seconds for aircraft and each transit source, after request completion. This interval is a trial; provider rate limits and update cadences are not confirmed. Bike stations are polled every minute and weather every ten minutes. Failed requests use exponential backoff up to 60 seconds or the normal interval, whichever is longer. HTTP 429 (rate limiting) waits at least 60 seconds; longer `Retry-After` instructions take precedence over that cap. This reduces request pressure but cannot guarantee that public feeds never rate-limit us. The server notifies browsers immediately after a successful vehicle refresh; browsers also check every 5 seconds as a fallback without making extra upstream requests. Bike and weather snapshots are checked every 30 seconds. WebSockets do not increase provider update frequency, and a refresh can contain unchanged positions. Map symbols interpolate between received positions for eight seconds; those intermediate positions are visual estimates, not new observations. The shorter polling delay may reduce animation pauses, but request time, unchanged positions and backoff can still cause stops. Known positions older than two minutes fade.

Trails are kept only in the browser, for up to 15 minutes and 120 distinct displayed positions per visible vehicle. They start collecting when the map opens, disappear when it reloads or a vehicle is hidden, and extend only to the current animated icon. They include interpolated visual estimates and do not represent a complete or confirmed route.

## Development

```sh
npm --prefix web run build
npm --prefix web test
go test -race ./...
go vet ./...
mkdir -p bin
go build -o bin/gta-live ./cmd/server
PORT=8080 ./bin/gta-live
```

For frontend development, keep Go running on port 8080 and run `npm --prefix web run dev` in another terminal. Open http://127.0.0.1:5173; Vite reloads the frontend and proxies API requests to Go.

The frontend must be built before direct Go builds/tests because `web/dist/` is embedded. Rebuild and restart the Go process after frontend changes when using the packaged binary. Node.js is not needed at runtime.

### Project structure

```text
cmd/server/       Application startup and HTTP server
internal/         Go configuration, feed clients, state, models, and API
web/src/          Svelte interface, map components, helpers, and SVG images
docs/             Architecture and data-source references
```

Tests and their `testdata` fixtures live alongside the code they exercise. Docker files and the startup script are at the project root.

### Configuration and local files

`PORT` is the only supported application environment variable. It is required by native runs and must be 1-65535. [.env.example](./.env.example) lists the setting, but Go does not automatically load `.env` files. Docker Compose can read `PORT` from a local `.env`; a shell variable takes precedence. With Compose, `PORT` controls the host port (default 8080) while the container always listens on 8080.

For native runs, start the backend from a writable working directory. Transit schedules are cached under `data/gtfs/` and refreshed daily; Docker stores that directory in its named volume instead. The cache can be deleted while the app is stopped; it will be downloaded again.

### What belongs in Git

- Commit application source, tests, documentation, dependency manifests/lockfiles, `.env.example`, and the Docker/Compose/startup configuration.
- Keep the captured public-feed fixtures in [ADS-B testdata](./internal/feed/adsb/testdata) and [GTFS-Realtime testdata](./internal/feed/gtfsrt/testdata): they are required by offline tests, not downloaded runtime caches.
- [.gitignore](./.gitignore) excludes local environment files, private keys/certificates, schedule caches, binaries, dependencies, generated frontend output, logs, and local editor files. Never commit credentials.
- [.dockerignore](./.dockerignore) sends only application build inputs to Docker, excluding local credentials, runtime data, and unrelated files.

## Limitations

- GO Transit and UP Express are not connected. They require Metrolinx API access; no GO/UP fetcher or key configuration is implemented.
- The connected TTC surface feed does not provide subway positions.
- Transit modes and destinations come from the scheduled route/trip, not confirmed physical vehicle types or live destination changes.
- Aircraft destinations are unavailable. Altitude is labelled barometric or geometric, not height above ground; explicit ground reports remain distinct from zero altitude.
- Feed observations can be delayed, missing, or unchanged. Retained positions are not proof that a vehicle is still there.
- No persistent position history, arrivals, route geometry, replay, or alerts.

## Documentation

- [Architecture and API](./docs/ARCHITECTURE.md)
- [Data sources and access](./docs/DATA_SOURCES.md)
- [Agent contribution guidance](./AGENTS.md)

## Attribution

Data: [adsb.lol](https://adsb.lol/), [TTC / Toronto Open Data](https://open.toronto.ca/dataset/ttc-bustime-real-time-next-vehicle-arrival-nvas/), [MiWay / City of Mississauga](https://www.mississauga.ca/miway-transit/developer-download/), [Bike Share Toronto](https://bikesharetoronto.com/), and [Environment and Climate Change Canada](https://eccc-msc.github.io/open-data/licence/readme_en/).

Basemap: [OpenFreeMap](https://openfreemap.org/), OpenMapTiles, and OpenStreetMap contributors. Map and feed attribution links are also displayed in the application. Refer to each provider's terms before redistributing its data.

Vehicle and interface icons: [Phosphor Icons](https://phosphoricons.com/) under the [MIT licence](https://github.com/phosphor-icons/core/blob/main/LICENSE). These SVGs live in [web/src/images](./web/src/images), shared by map markers, controls, filters, lists, and details. Aircraft rotation still follows ground track; transit icons stay upright. Each Phosphor SVG includes its licence notice and is copied unchanged into the frontend build.

The GTA Live brand mark in the same folder is used for the header and favicon.
