# Agent guide

Read [README](./README.md), [architecture](./docs/ARCHITECTURE.md), and [data sources](./docs/DATA_SOURCES.md) before changing code.

## Project structure

- `cmd/server`: configuration, HTTP server, source wiring, and shutdown.
- `internal/config`: environment configuration and validation.
- `internal/feed/adsb`: aircraft JSON client and normalization.
- `internal/feed/gtfsrt`: shared transit client, schedule cache, normalization, and source coordinator.
- `internal/feed/ttc` and `internal/feed/miway`: agency-specific configuration.
- `internal/feed/places`: Bike Share and weather clients, polling, and snapshots.
- `internal/feed/poll.go`: independent source polling, retries, and health reporting.
- `internal/model`, `internal/state`, and `internal/api`: shared records, synchronized snapshots, and HTTP handlers.
- `web/src/App.svelte`: live API polling, filters, selection, and component coordination.
- `web/src/components`: map lifecycle, sidebar/list, layer controls, source status, and vehicle details.
- `web/src/lib`: shared JavaScript helpers for vehicles, motion, trails, layers, icons, and viewport bounds.
- `web/src/images`: SVG icons and branding.
- `web/tests`: frontend regression tests, run with `npm --prefix web test`.
- `web/embed.go`: serves the built frontend from the Go binary.
- `internal/feed/*/testdata`: captured public-feed fixtures used by offline tests.
- `docs`: architecture and data-source references. Keep setup in the root README and coding-agent instructions in this file.

The application uses HTTP snapshots, WebSocket update notifications, in-memory vehicle state, and disk schedule caches. There is no frontend router, database, or persistent history pipeline.

## Changes

- Keep changes focused and follow existing helpers, naming, formatting, and UI conventions.
- Keep comments short and sentence-case, using the language's normal syntax. Comment non-obvious behavior, not what the code already says. Preserve licence notices and compiler directives.
- Prefer standard-library Go and existing dependencies. Keep components and functions focused.
- Pass `context.Context` through I/O and polling. Every goroutine needs an owner and cancellation path.
- Wrap errors with context and surface failures through logging and source/UI status. Preserve last-good positions when a source fails.
- Keep each source's IDs, snapshots, status, and schedule cache isolated.
- Published pointer fields in stored vehicles/statuses must remain immutable.
- Use Svelte 5 with JavaScript and CSS; reuse shared formatting, validation, layer, and viewport helpers.
- Preserve accessible controls, responsive layouts, reduced motion, and map/data attribution.
- Update documentation when changing behavior, configuration, or data sources.
- Do not create progress logs or automatically commit/push changes.

## Feed handling

- Verify official documentation and actual responses before adding a source or relying on new fields. Record endpoint/authentication changes in the data-source reference.
- Never fabricate positions or infer missing speed, observation time, altitude, or vehicle type.
- Validate identifiers, finite numbers, coordinate ranges, and optional metadata. Keep units explicit.
- Distinguish provider observation time from backend fetch time and browser refresh time.
- Treat feed text as untrusted. Use escaped Svelte output or `textContent`, never feed-derived `innerHTML`.
- Keep HTTP timeouts, response-size limits, a descriptive User-Agent, and retry backoff. Respect provider quotas; avoid running duplicate backends.
- Do not bypass authentication. Never commit or log API keys or private `.env` contents.

## Validation

Install frontend dependencies with `npm --prefix web ci` on a fresh checkout. Then run:

```sh
npm --prefix web run build
npm --prefix web test
go test -race ./...
go vet ./...
mkdir -p bin
go build -o bin/gta-live ./cmd/server
```

The frontend build must precede Go builds/tests because `web/dist/` is embedded. The commands above build the frontend, run frontend tests and Go race tests, run `go vet`, and build the standalone binary.

Container changes should also pass `sh -n start.sh`, `docker compose config --quiet`, and a Docker build/start smoke test. Keep the final image non-root, retain schedule caches in the named volume, and exclude credentials/local data from build context. Stop verification containers without deleting user data or volumes.

Keep automated tests offline: use captured fixtures and local HTTP test servers. Add focused regression cases for changed behavior. For UI changes, verify relevant filters, search/selection, hover/details, recentering, API-failure recovery, and mobile layout. Do not stop unrelated processes; stop verification-only helpers when finished.
