#!/bin/sh
set -e

echo "Running database migrations..."
./carbonara-backend migrate

echo "Running database seeders..."
if [ -f "seeders/runall.sql" ]; then
  cd seeders
  PGPASSWORD=${APP_POSTGRES_PASSWORD} psql -h ${APP_POSTGRES_HOST} -p ${APP_POSTGRES_PORT} -U ${APP_POSTGRES_USER} -d ${APP_POSTGRES_DB} -f runall.sql || true
  cd ..
fi

echo "Starting application..."
exec "$@"
