#!/bin/sh
set -e

echo "=========================================="
echo "  Stratologi Atlas"
echo "=========================================="

# Wait for PostgreSQL to be ready
echo "Waiting for database..."
until pg_isready -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" > /dev/null 2>&1; do
  sleep 1
done
echo "Database is ready."

# Check if database is already populated
COUNTRY_COUNT=$(psql "$DATABASE_URL" -t -c "SELECT COUNT(*) FROM paises;" 2>/dev/null | tr -d ' \n' || echo "0")

if [ "$COUNTRY_COUNT" -lt "100" ]; then
  echo "Restoring database from snapshot..."
  gunzip -c /docker/init.sql.gz | psql "$DATABASE_URL" > /dev/null 2>&1
  echo "Done! 195 countries, 3.5k states, 4.9M cities loaded."
else
  echo "Database already populated ($COUNTRY_COUNT countries). Skipping restore."
fi

echo ""
echo "Starting Stratologi Atlas API on :${PORT:-8080}..."
exec ./api
