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

# Stage 2: Minimal runtime image
FROM alpine:3.20

RUN apk add --no-cache \
    ca-certificates \
    postgresql-client \
    gzip

WORKDIR /app

# Copy binary
COPY --from=builder /app/bin/api ./api

# Copy database snapshot (195 countries, 3.5k states, 4.9M cities)
COPY docker/init.sql.gz /docker/init.sql.gz

# Copy entrypoint
COPY docker-entrypoint.sh ./docker-entrypoint.sh
RUN chmod +x ./docker-entrypoint.sh

EXPOSE 8080

ENTRYPOINT ["./docker-entrypoint.sh"]
