# =============================================================================
# Stratologi Atlas — Dockerfile
# Multi-stage build: builder → runtime
# =============================================================================

# Stage 1: Build the Go binary
FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o /app/bin/api ./cmd/api/main.go

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o /app/bin/importer ./cmd/importer/main.go

# Stage 2: Minimal runtime image
FROM alpine:3.20

RUN apk add --no-cache \
    ca-certificates \
    curl \
    postgresql-client \
    wget

WORKDIR /app

# Copy binaries
COPY --from=builder /app/bin/api       ./api
COPY --from=builder /app/bin/importer  ./importer

# Copy schema and scripts
COPY schema.sql          ./schema.sql
COPY scripts/paises_lista.json ./scripts/paises_lista.json
COPY .env.example        ./.env.example

# Copy entrypoint
COPY docker-entrypoint.sh ./docker-entrypoint.sh
RUN chmod +x ./docker-entrypoint.sh

EXPOSE 8080

ENTRYPOINT ["./docker-entrypoint.sh"]
