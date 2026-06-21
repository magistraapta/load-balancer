#!/bin/sh
set -e

# Run database migrations before starting the server.
# Postgres readiness is guaranteed by the compose healthcheck (depends_on:
# condition: service_healthy), so a single attempt is normally enough. We retry
# a few times anyway to stay robust against transient connection blips.
attempts=0
until /www/main artisan migrate; do
  attempts=$((attempts + 1))
  if [ "$attempts" -ge 10 ]; then
    echo "migrate: giving up after $attempts attempts" >&2
    exit 1
  fi
  echo "migrate: database not ready, retrying in 2s ($attempts/10)..." >&2
  sleep 2
done

exec /www/main
