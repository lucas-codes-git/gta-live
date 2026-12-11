#!/bin/sh
set -eu

if [ "$#" -ne 0 ]; then
    printf 'Usage: PORT=8080 ./start.sh\n' >&2
    exit 2
fi

cd "$(dirname "$0")"

if ! command -v docker >/dev/null 2>&1; then
    printf 'Docker is required. Install Docker Desktop or Docker Engine with Compose.\n' >&2
    exit 1
fi
if ! docker compose version >/dev/null 2>&1; then
    printf 'Docker Compose is required. Install a current Compose plugin.\n' >&2
    exit 1
fi
if ! docker info >/dev/null; then
    printf 'Start Docker Desktop or the Docker daemon, then run this script again.\n' >&2
    exit 1
fi

docker compose up --build --detach --wait --wait-timeout 120
address=$(docker compose port app 8080)
printf '\nGTA Live: http://%s/gta-live\nLogs: docker compose logs -f app\nStop: docker compose down\n' "$address"
