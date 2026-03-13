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
	Health      *handlers.HealthHandler
	Pais        *handlers.PaisHandler
	Estado      *handlers.EstadoHandler
	Cidade      *handlers.CidadeHandler
	Buscar      *handlers.BuscarHandler
	Bairro      *handlers.BairroHandler
	Logradouro  *handlers.LogradouroHandler
	CEP         *handlers.CEPHandler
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

	// ── Countries ───────────────────────────────────────────────────────────
	r.GET("/countries", deps.Pais.List)
	r.GET("/countries/:id", deps.Pais.GetByID)
	r.GET("/countries/:id/states", deps.Estado.ListByPais)
	r.GET("/countries/:id/cities", deps.Cidade.ListByPais)

	// ── States ──────────────────────────────────────────────────────────────
	r.GET("/states", deps.Estado.List)
	r.GET("/states/:id", deps.Estado.GetByID)
	r.GET("/states/:id/cities", deps.Cidade.ListByEstado)

	// ── Cities ──────────────────────────────────────────────────────────────
	r.GET("/cities", deps.Cidade.List)
	r.GET("/cities/:id", deps.Cidade.GetByID)
	r.GET("/cities/:id/neighborhoods", deps.Bairro.ListByCidade)
	r.GET("/cities/:id/streets", deps.Logradouro.ListByCidade)
	r.GET("/cities/:id/postal-codes", deps.CEP.ListByCidade)

	// ── Neighborhoods ────────────────────────────────────────────────────────
	r.GET("/neighborhoods", deps.Bairro.List)
	r.GET("/neighborhoods/:id", deps.Bairro.GetByID)
	r.GET("/neighborhoods/:id/streets", deps.Logradouro.ListByBairro)
	r.GET("/neighborhoods/:id/postal-codes", deps.CEP.ListByBairro)

	// ── Streets ──────────────────────────────────────────────────────────────
	r.GET("/streets", deps.Logradouro.List)
	r.GET("/streets/:id", deps.Logradouro.GetByID)

	// ── Postal Codes ─────────────────────────────────────────────────────────
	r.GET("/postal-codes/:cep", deps.CEP.GetByCEP)

	// ── States (extended) ────────────────────────────────────────────────────
	r.GET("/states/:id/neighborhoods", deps.Bairro.ListByEstado)

	// ── Search ──────────────────────────────────────────────────────────────
	r.GET("/search/country", deps.Buscar.Pais)
	r.GET("/search/state", deps.Buscar.Estado)
	r.GET("/search/city", deps.Buscar.Cidade)
	r.GET("/search/neighborhood", deps.Bairro.Search)
	r.GET("/search/street", deps.Logradouro.Search)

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
			"GET /health":                      "API and database health check",
			"GET /countries":                   "List all countries (paginated) — ?page&limit&lang",
			"GET /countries/:id":               "Get country by ID — ?lang",
			"GET /countries/:id/states":        "List states of a country",
			"GET /countries/:id/cities":        "List cities of a country (paginated) — ?page&limit&lang",
			"GET /states":                      "List all states (paginated) — ?page&limit&lang",
			"GET /states/:id":                  "Get state by ID — ?lang",
			"GET /states/:id/cities":           "List cities of a state (paginated) — ?page&limit&lang",
			"GET /cities":                      "List all cities (paginated) — ?page&limit&lang",
			"GET /cities/:id":                  "Get city by ID — ?lang",
			"GET /search/country?name=":        "Search country by name (ILIKE) — ?name&lang",
			"GET /search/state?name=":          "Search state by name (ILIKE) — ?name&lang",
			"GET /search/city?name=":           "Search city by name (ILIKE) — ?name&lang",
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
