// Package main is the entry point for the Stratologi Atlas API server.
//
// @title           Stratologi Atlas API
// @version         1.0.0
// @description     REST API for geographic data: countries (países), states (estados), and cities (cidades). Supports Portuguese and English localisation via the `lang` query parameter.
//
// @contact.name    Stratologi
// @contact.url     https://github.com/stratologi/atlas
//
// @license.name    MIT
// @license.url     https://opensource.org/licenses/MIT
//
// @host            localhost:8080
// @BasePath        /
//
// @schemes         http https
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/stratologi/atlas/internal/config"
	"github.com/stratologi/atlas/internal/database"
	"github.com/stratologi/atlas/internal/handlers"
	"github.com/stratologi/atlas/internal/repository"
	"github.com/stratologi/atlas/internal/router"
	"github.com/stratologi/atlas/internal/services"

	_ "github.com/stratologi/atlas/docs"
)

func main() {
	// Load .env if present. In production (Railway, Render, etc.) environment
	// variables are injected directly, so a missing .env file is not an error.
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		log.Printf("WARN: could not load .env file: %v", err)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("FATAL: configuration error: %v", err)
	}

	// Set Gin mode before creating the engine.
	gin.SetMode(cfg.GinMode)

	// Establish the database connection pool.
	pool, err := database.New(cfg)
	if err != nil {
		log.Fatalf("FATAL: database connection failed: %v", err)
	}
	defer pool.Close()
	log.Println("INFO: database connection pool established")

	// Wire repositories.
	paisRepo        := repository.NewPaisRepository(pool)
	estadoRepo      := repository.NewEstadoRepository(pool)
	cidadeRepo      := repository.NewCidadeRepository(pool)
	bairroRepo      := repository.NewBairroRepository(pool)
	logradouroRepo  := repository.NewLogradouroRepository(pool)
	cepRepo         := repository.NewCEPRepository(pool)

	// Wire handlers.
	deps := router.Dependencies{
		Health:     handlers.NewHealthHandler(pool),
		Pais:       handlers.NewPaisHandler(paisRepo),
		Estado:     handlers.NewEstadoHandler(estadoRepo, paisRepo),
		Cidade:     handlers.NewCidadeHandler(cidadeRepo, paisRepo, estadoRepo),
		Buscar:     handlers.NewBuscarHandler(paisRepo, estadoRepo, cidadeRepo),
		Bairro:     handlers.NewBairroHandler(bairroRepo, cidadeRepo, estadoRepo),
		Logradouro: handlers.NewLogradouroHandler(logradouroRepo, bairroRepo, cidadeRepo),
		CEP:        handlers.NewCEPHandler(cepRepo, bairroRepo, cidadeRepo, services.NewViaCEPService()),
	}

	// Build router.
	r := router.New(deps)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.ServerPort),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start the server in a goroutine so we can listen for shutdown signals.
	go func() {
		log.Printf("INFO: Stratologi Atlas API listening on :%s", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("FATAL: server error: %v", err)
		}
	}()

	// Wait for SIGINT or SIGTERM (Docker stop, Ctrl+C, Railway shutdown).
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("INFO: shutting down server...")

	// Give in-flight requests up to 10 seconds to complete.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("FATAL: forced shutdown: %v", err)
	}

	log.Println("INFO: server stopped")
}
