#!/bin/sh
set -e

echo "==> running migrations"
goose up

if [ "${SEED:-true}" = "true" ]; then
  echo "==> seeding adversaries"
  seed /app/data/adversaries.json
fi

echo "==> starting: $*"
exec "$@"
