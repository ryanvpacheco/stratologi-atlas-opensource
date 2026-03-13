package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// HealthHandler handles the GET /health endpoint.
type HealthHandler struct {
	db *pgxpool.Pool
}

// NewHealthHandler creates a new HealthHandler.
func NewHealthHandler(db *pgxpool.Pool) *HealthHandler {
	return &HealthHandler{db: db}
}

// Check responds with the current health status of the service and its database dependency.
// Returns 200 when healthy, 503 when the database is unreachable.
//
//	@Summary		Health check
//	@Description	Returns the operational status of the API and its PostgreSQL database connection. Use this endpoint for liveness and readiness probes.
//	@Tags			Health
//	@Produce		json
//	@Success		200	{object}	map[string]interface{}	"API and database are healthy"
//	@Failure		503	{object}	map[string]interface{}	"Database is unreachable"
//	@Router			/health [get]
func (h *HealthHandler) Check(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	dbStatus := "ok"
	httpStatus := http.StatusOK

	if err := h.db.Ping(ctx); err != nil {
		dbStatus = "unreachable"
		httpStatus = http.StatusServiceUnavailable
	}

	status := "ok"
	if httpStatus != http.StatusOK {
		status = "degraded"
	}

	c.JSON(httpStatus, gin.H{
		"status":    status,
		"database":  dbStatus,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}
