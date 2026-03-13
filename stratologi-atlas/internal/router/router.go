// Package router wires together all Gin routes with their handlers and middlewares.
package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	ginSwagger "github.com/swaggo/gin-swagger"
	swaggerFiles "github.com/swaggo/files"
	"github.com/stratologi/atlas/internal/handlers"
)

// Dependencies groups all handler instances required to build the router.
type Dependencies struct {
	Health  *handlers.HealthHandler
	Pais    *handlers.PaisHandler
	Estado  *handlers.EstadoHandler
	Cidade  *handlers.CidadeHandler
	Buscar  *handlers.BuscarHandler
}

// New creates and configures a Gin engine with all routes registered.
func New(deps Dependencies) *gin.Engine {
	r := gin.New()

	// Structured recovery — returns JSON 500 instead of plain text panic dump.
	r.Use(gin.Recovery())

	// Request logger (only in non-release builds; in release Gin skips color codes).
	r.Use(gin.Logger())

	// Security headers middleware — applied to every response.
	r.Use(securityHeaders())

	// CORS — open for public read-only API.
	r.Use(corsHeaders())

	// 405 handler — return JSON instead of Gin's default plain text.
	r.HandleMethodNotAllowed = true
	r.NoMethod(func(c *gin.Context) {
		c.JSON(http.StatusMethodNotAllowed, gin.H{
			"success": false,
			"error":   "method not allowed",
		})
	})

	// 404 handler.
	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "route not found",
		})
	})

	// ── Health ──────────────────────────────────────────────────────────────
	r.GET("/health", deps.Health.Check)

	// ── Root ────────────────────────────────────────────────────────────────
	r.GET("/", apiInfo)

	// ── Países ──────────────────────────────────────────────────────────────
	r.GET("/paises", deps.Pais.List)
	r.GET("/paises/:id", deps.Pais.GetByID)
	r.GET("/paises/:id/estados", deps.Estado.ListByPais)
	r.GET("/paises/:id/cidades", deps.Cidade.ListByPais)

	// ── Estados ─────────────────────────────────────────────────────────────
	r.GET("/estados", deps.Estado.List)
	r.GET("/estados/:id", deps.Estado.GetByID)
	r.GET("/estados/:id/cidades", deps.Cidade.ListByEstado)

	// ── Cidades ─────────────────────────────────────────────────────────────
	r.GET("/cidades", deps.Cidade.List)
	r.GET("/cidades/:id", deps.Cidade.GetByID)

	// ── Buscar ──────────────────────────────────────────────────────────────
	r.GET("/buscar/pais", deps.Buscar.Pais)
	r.GET("/buscar/estado", deps.Buscar.Estado)
	r.GET("/buscar/cidade", deps.Buscar.Cidade)

	// ── Swagger UI ──────────────────────────────────────────────────────────
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return r
}

// apiInfo handles GET / — returns API metadata and the list of available endpoints.
func apiInfo(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success":     true,
		"name":        "Stratologi Atlas",
		"description": "REST API for geographic data: countries, states, and cities",
		"version":     "1.0.0",
		"endpoints": gin.H{
			"GET /health":                   "API and database health check",
			"GET /paises":                   "List all countries (paginated) — ?page&limit&lang",
			"GET /paises/:id":               "Get country by ID — ?lang",
			"GET /paises/:id/estados":       "List states of a country",
			"GET /paises/:id/cidades":       "List cities of a country (paginated) — ?page&limit&lang",
			"GET /estados":                  "List all states (paginated) — ?page&limit&lang",
			"GET /estados/:id":              "Get state by ID — ?lang",
			"GET /estados/:id/cidades":      "List cities of a state (paginated) — ?page&limit&lang",
			"GET /cidades":                  "List all cities (paginated) — ?page&limit&lang",
			"GET /cidades/:id":              "Get city by ID — ?lang",
			"GET /buscar/pais?nome=":        "Search country by name (ILIKE) — ?nome&lang",
			"GET /buscar/estado?nome=":      "Search state by name (ILIKE) — ?nome&lang",
			"GET /buscar/cidade?nome=":      "Search city by name (ILIKE) — ?nome&lang",
		},
	})
}

// securityHeaders returns a middleware that sets basic security response headers.
func securityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Next()
	}
}

// corsHeaders returns a middleware that allows cross-origin GET requests.
// This API is read-only and public, so an open CORS policy is appropriate.
func corsHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Accept, Content-Type")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
