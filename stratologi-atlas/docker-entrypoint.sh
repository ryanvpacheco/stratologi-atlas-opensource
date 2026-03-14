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

# Apply schema
echo "Applying schema..."
psql "$DATABASE_URL" -f schema.sql > /dev/null 2>&1
echo "Schema applied."

# Check if database is already populated
COUNTRY_COUNT=$(psql "$DATABASE_URL" -t -c "SELECT COUNT(*) FROM paises;" 2>/dev/null | tr -d ' \n' || echo "0")

if [ "$COUNTRY_COUNT" -lt "100" ]; then
  echo ""
  echo "Database is empty. Starting data import..."
  echo "This may take 5-10 minutes on first run."
  echo ""

  # Download allCountries.txt if not present
  GEONAMES_FILE="${GEONAMES_FILE:-/data/allCountries.txt}"

  if [ ! -f "$GEONAMES_FILE" ]; then
    echo "Downloading GeoNames data (~500MB compressed)..."
    mkdir -p /data
    wget -q --show-progress \
      -O /data/allCountries.zip \
      https://download.geonames.org/export/dump/allCountries.zip
    echo "Extracting..."
    cd /data && unzip -q allCountries.zip && cd /app
    echo "Download complete."
  fi

  echo "Importing all countries..."
  ./importer --file "$GEONAMES_FILE" --all
  echo "Import complete!"
else
  echo "Database already populated ($COUNTRY_COUNT countries). Skipping import."
fi

echo ""
echo "Starting Stratologi Atlas API on :${PORT:-8080}..."
exec ./api
