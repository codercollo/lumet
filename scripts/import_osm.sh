#!/usr/bin/env bash
set -euo pipefail

PBF_PATH="${1:-${OSM_PBF_PATH:-}}"
DATABASE_URL="${DATABASE_URL:-postgres://lumet:lumet@localhost:5432/lumet?sslmode=disable}"

if [ -z "$PBF_PATH" ] || [ ! -f "$PBF_PATH" ]; then
  echo "usage: $0 /path/to/extract.osm.pbf" >&2
  exit 1
fi

if ! command -v osm2pgsql >/dev/null 2>&1; then
  echo "osm2pgsql is required to import OSM extracts" >&2
  exit 1
fi

echo "Importing OSM road network from $PBF_PATH..."
osm2pgsql \
  --create \
  --slim \
  --drop \
  --output-pgsql \
  --schema=osm \
  --database="$DATABASE_URL" \
  "$PBF_PATH"

echo "OSM import complete."
