# Architecture

## Repo layout

- [cmd/server](../cmd/server): starts the backend and connects everything.
- [internal/config](../internal/config): environment settings.
- [internal/feed](../internal/feed): fetches and cleans up provider data. Shared transit code lives in `gtfsrt`; TTC and MiWay have their own settings. Bike Share and weather live in `places`.
- [internal/model](../internal/model), [internal/state](../internal/state), and [internal/api](../internal/api): shared data, in-memory storage, and HTTP/WebSocket handlers.
- [web/src](../web/src): app entry point and shared styles.
  - [components](../web/src/components): UI and map components.
  - [lib](../web/src/lib): shared JavaScript helpers.
  - [images](../web/src/images): SVG assets.
- [web/tests](../web/tests): frontend tests. Go tests stay beside the code they test, with feed samples in `testdata` folders.
- [docs](.): app flow and data-source details. The main [README](../README.md) stays at the root for setup; [AGENTS.md](../AGENTS.md) stays there for coding-agent instructions.

Docker files, the start script, and dependency files stay beside the projects they configure. Built files, installed dependencies, local `.env` files, and downloaded schedules are ignored by Git.

## App flow

1. The Go backend polls the aircraft and transit feeds.
2. The latest vehicle data is stored in memory, replacing the previous data for that source.
3. The backend sends an `update` ping to the frontend through the WebSocket.
4. The frontend requests the latest vehicles and source status from the backend over HTTP.
5. The map updates automatically. No page refresh is needed.

The WebSocket only sends the ping, not the vehicle data. If a feed fails, the previous data stays on the map and an error is shown. There is no database or saved position history.

Transit schedule ZIPs are saved on disk to look up route names and scheduled destinations. Positions still come from the live feeds. Endpoints and storage details are in [Data sources](./DATA_SOURCES.md).

## Polling timers

[main.go](../cmd/server/main.go) starts a separate background loop for each source and sets its delay:

- Aircraft, TTC, and MiWay: 7 seconds.
- Bike Share stations: 1 minute.
- Weather: 10 minutes.

Each loop fetches once straight away, then waits before fetching again. These are resettable timers rather than fixed tickers: the wait starts after the request finishes, so the time between fetches is the delay plus the request time.

The vehicle loops use [feed.Poll](../internal/feed/poll.go). Bike Share and weather use the same approach in their own loops. A failed request waits longer before retrying, and rate-limit responses can extend that wait. Each source runs independently and does not update at the same time from the source.

## Frontend refresh

The frontend connects to the WebSocket when the page opens. Each `update` ping triggers a request for the latest data.

There is also a five-second check as a fallback if a ping is missed. Bike Share and weather are checked every 30 seconds. These requests read the backend's data in memory, not the providers directly.

## Fetch and motion timing

The backend waits seven seconds between requests, while the frontend animates movement over eight seconds. The shorter fetch delay gives the next update a chance to arrive before the current animation finishes.

For planes, the cycle is:

1. The backend fetches the latest positions and stores them in memory.
2. The WebSocket pings the frontend.
3. The frontend fetches the data and moves the plane icons toward those positions over eight seconds.
4. After a seven-second wait, the backend fetches again. If a new position arrives before the animation finishes, movement continues from the icon's current displayed position.

This gives roughly a one-second margin, not a guarantee that planes never stop. Request time, unchanged positions, or retry delays can still cause pauses. The same timing is used for TTC and MiWay.

## Docker start

With Docker running, from the project root:

```sh
./start.sh
```

This builds and starts the container in the background. The app runs at **http://localhost:8080/gta-live**.
