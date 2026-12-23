#!/bin/sh
# Join the API-only Docker network when both repositories run on the same engine.
set -eu
cd "$(dirname "$0")/.."
if ! docker network inspect monitor-rest-v1 >/dev/null 2>&1; then
  docker network create monitor-rest-v1 >/dev/null || docker network inspect monitor-rest-v1 >/dev/null
fi
exec docker compose -f compose.yaml -f compose.local.yaml "$@"
