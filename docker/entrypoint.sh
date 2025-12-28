#!/bin/sh
set -e

if [ -z "$DB_DSN" ]; then
  echo "DB_DSN is not set"
  exit 1
fi

echo "Running migrations..."
/app/goose -dir /app/migrations postgres "$DB_DSN" up

echo "Starting playlist-service..."
exec /app/playlist-service
