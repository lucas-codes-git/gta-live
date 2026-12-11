# GTA Live

A live map of aircraft, TTC buses and streetcars, and MiWay buses around the Greater Toronto Area. It also shows Bike Share stations and weather for Pearson and Billy Bishop.

Built for a work hackathon with Go, Svelte 5, and MapLibre GL JS. GO Transit and UP Express are not connected yet.

## Start with Docker

With Docker running, from the project root:

```sh
./start.sh
```

The script builds the app and starts the container in the background. Go and Node.js do not need to be installed locally.

The app runs at **http://localhost:8080/gta-live**.

Only one backend should be running to avoid duplicate feed requests. Running `./start.sh` again rebuilds the app after code changes.

## Environment

[.env.example](./.env.example) contains:

```env
PORT=8080
```

A local `.env` can set a different host port. The default is 8080. The connected feeds do not need API keys.

## Stop the container

```sh
docker compose down
```

This keeps the cached transit schedules in the Docker volume.

## More details

- [Repo layout, app flow, and polling](./docs/ARCHITECTURE.md)
- [Data endpoints and storage](./docs/DATA_SOURCES.md)

## Credits

Data: [adsb.lol](https://adsb.lol/), [TTC / Toronto Open Data](https://open.toronto.ca/dataset/ttc-bustime-real-time-next-vehicle-arrival-nvas/), [MiWay](https://www.mississauga.ca/miway-transit/developer-download/), [Bike Share Toronto](https://bikesharetoronto.com/), and [Environment and Climate Change Canada](https://eccc-msc.github.io/open-data/licence/readme_en/).

Map: [OpenFreeMap](https://openfreemap.org/), [OpenMapTiles](https://www.openmaptiles.org/), and [OpenStreetMap contributors](https://www.openstreetmap.org/copyright).

Icons: [Phosphor Icons](https://phosphoricons.com/) under the [MIT licence](https://github.com/phosphor-icons/core/blob/main/LICENSE). Licence notices stay in the SVG files.
