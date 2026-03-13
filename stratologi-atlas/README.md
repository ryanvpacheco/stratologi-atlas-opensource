# Stratologi Atlas

> Free and open-source REST API for worldwide geographic data — countries, states, cities, neighborhoods, streets, and postal codes.

[![CI](https://github.com/stratologi/atlas/actions/workflows/ci.yml/badge.svg)](https://github.com/stratologi/atlas/actions)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](../LICENSE)
[![Go 1.23](https://img.shields.io/badge/Go-1.23-00ADD8.svg)](https://go.dev)

---

## What is this?

Stratologi Atlas is a community-driven geographic data API. Anyone can use it, deploy it, and contribute data for any country. The goal is to be the most complete free geographic API with support for multiple languages (PT/EN) and deep hierarchy — from country down to postal code.

**Current coverage:**

| Resource | Count |
|---|---|
| Countries | 195 (all UN-recognized) |
| States / Provinces | 3,553 |
| Cities | 4,935,680 |
| Neighborhoods (BR) | coming soon |
| Streets (BR) | coming soon |
| Postal codes (BR) | coming soon |

---

## Quick start

### Requirements

- [Go 1.23+](https://go.dev/dl/)
- PostgreSQL 16+
- `make` (optional)

### 1. Clone

```bash
git clone https://github.com/stratologi/atlas.git
cd atlas/stratologi-atlas
```

### 2. Configure environment

```bash
cp .env.example .env
# Edit .env with your database credentials
```

### 3. Apply schema and seed

```bash
make migrate
```

### 4. Import world data (countries, states, cities)

```bash
# Download GeoNames allCountries.txt (~1.5GB) from geonames.org
make import
```

### 5. (Optional) Import Brazil data — neighborhoods, streets, CEPs

```bash
# Download brazil-latest.osm.pbf from geofabrik.de
make import-br
```

### 6. Start the server

```bash
make run
```

API available at `http://localhost:8080` · Swagger UI at `http://localhost:8080/swagger/index.html`

---

## API Endpoints

### Base

```
GET /           API metadata and endpoint list
GET /health     API and database health check
```

### Countries

```
GET /countries                   List all countries (paginated)
GET /countries/:id               Get country by ID
GET /countries/:id/states        List states of a country
GET /countries/:id/cities        List cities of a country
```

### States

```
GET /states                      List all states (paginated)
GET /states/:id                  Get state by ID
GET /states/:id/cities           List cities of a state
GET /states/:id/neighborhoods    List neighborhoods of a state (BR)
```

### Cities

```
GET /cities                      List all cities (paginated)
GET /cities/:id                  Get city by ID
GET /cities/:id/neighborhoods    List neighborhoods of a city (BR)
GET /cities/:id/streets          List streets of a city (BR)
GET /cities/:id/postal-codes     List postal codes of a city (BR)
```

### Neighborhoods (Brazil)

```
GET /neighborhoods               List all neighborhoods (paginated)
GET /neighborhoods/:id           Get neighborhood by ID
GET /neighborhoods/:id/streets   List streets of a neighborhood
GET /neighborhoods/:id/postal-codes  List postal codes of a neighborhood
```

### Streets (Brazil)

```
GET /streets                     List all streets (paginated)
GET /streets/:id                 Get street by ID
```

### Postal Codes (Brazil)

```
GET /postal-codes/:cep           Get full address by CEP (e.g. 01310100 or 01310-100)
```

### Search

```
GET /search/country?name=        Search country by name
GET /search/state?name=          Search state by name
GET /search/city?name=           Search city by name
GET /search/neighborhood?name=   Search neighborhood by name (BR)
GET /search/street?name=         Search street by name (BR)
```

### Query parameters

| Parameter | Values | Default | Description |
|---|---|---|---|
| `lang` | `pt`, `en` | `pt` | Language for country names |
| `page` | integer >= 1 | `1` | Page number |
| `limit` | 1–100 | `20` | Items per page |

---

## Response format

### Paginated list

```json
{
  "success": true,
  "data": [...],
  "pagination": {
    "page": 1,
    "limit": 20,
    "total": 195,
    "total_pages": 10
  }
}
```

### Single item

```json
{
  "success": true,
  "data": {
    "id": 32,
    "nome_pt": "Brasil",
    "nome_en": "Brazil",
    "codigo_iso2": "BR",
    "codigo_iso3": "BRA",
    "capital": "Brasília",
    "continente": "América",
    "moeda": "Real (BRL)",
    "idioma": "Português"
  }
}
```

### Postal code lookup

```json
{
  "success": true,
  "data": {
    "cep": "01310100",
    "logradouro": "Avenida Paulista",
    "bairro": "Bela Vista",
    "cidade": "São Paulo",
    "estado": "SP"
  }
}
```

### Error

```json
{
  "success": false,
  "error": "city not found"
}
```

---

## Makefile

```bash
make run          # Start in development mode
make build        # Compile binary to ./bin/
make migrate      # Apply schema.sql to the database
make import       # Run GeoNames world importer
make import-br    # Run Brazil OSM importer (neighborhoods, streets, CEPs)
make tidy         # go mod tidy
make vet          # go vet ./...
make test         # go test ./...
```

---

## Project structure

```
stratologi-atlas/
├── cmd/
│   ├── api/                     API server entry point
│   ├── importer/                GeoNames world data importer
│   └── br-importer/             Brazil OSM data importer
├── internal/
│   ├── config/                  Environment variables
│   ├── database/                pgx connection pool
│   ├── handlers/                Gin HTTP handlers
│   ├── models/                  Data structs + Swagger types
│   ├── repository/              Database queries (no ORM)
│   ├── router/                  Routes and middlewares
│   ├── importer/                GeoNames import pipeline
│   └── brimporter/              Brazil OSM import pipeline
├── contributions/               Community data contributions per country
│   └── BR/                      Brazil data
├── scripts/                     Data scripts and country list
├── schema.sql                   PostgreSQL DDL
├── .env.example                 Environment template
├── Makefile
└── go.mod
```

---

## Contributing

This project is community-driven. You can contribute:

- **Data** — add or fix geographic data for any country (no coding required)
- **Code** — new features, bug fixes, new country importers
- **Docs** — improve documentation

See [CONTRIBUTING.md](../CONTRIBUTING.md) for details.

Each country has its own folder under `contributions/`. To add data for a country, just create `contributions/XX/data.json` and open a Pull Request.

---

## License

[MIT](../LICENSE) — free to use, modify, and distribute.
