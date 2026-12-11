# GTA Live

A live map of aircraft, TTC buses and streetcars, and MiWay buses around the Greater Toronto Area. It also shows Bike Share stations and weather for Pearson and Billy Bishop.

## Start Docker

With Docker running, from the project root:

```sh
./start.sh
```

The script builds the app and starts the container

The app runs at **http://localhost:8080/gta-live**.

## Environment

[.env.example](./.env.example)

A local `.env` can set a different host port. The default is 8080. The connected feeds do not need API keys. If Metrolinx vehicles are added, an api key is required

## Stop the container

```sh
docker compose down
```

This keeps the cached transit schedules in the Docker volume.

## More details

- [Repo layout, app flow, and polling](./docs/ARCHITECTURE.md)
- [Data endpoints and storage](./docs/DATA_SOURCES.md)
