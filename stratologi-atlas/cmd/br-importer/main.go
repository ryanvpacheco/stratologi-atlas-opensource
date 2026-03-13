// Command br-importer imports Brazilian neighborhoods, streets, and postal codes
// from an OpenStreetMap PBF file into the stratologi_atlas database.
//
// Usage:
//
//	go run ./cmd/br-importer --pbf ../brazil-latest.osm.pbf
package main

import (
	"context"
	"flag"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/stratologi/atlas/internal/brimporter"
	"github.com/stratologi/atlas/internal/config"
	"github.com/stratologi/atlas/internal/database"
)

func main() {
	pbfPath := flag.String("pbf", "../brazil-latest.osm.pbf", "path to the Brazil OSM PBF file")
	skipBairros := flag.Bool("skip-bairros", false, "skip importing bairros")
	skipLogradouros := flag.Bool("skip-logradouros", false, "skip importing logradouros")
	skipCEPs := flag.Bool("skip-ceps", false, "skip importing CEPs")
	flag.Parse()

	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		log.Printf("WARN: .env not loaded: %v", err)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("FATAL: config: %v", err)
	}

	ctx := context.Background()

	pool, err := database.New(cfg)
	if err != nil {
		log.Fatalf("FATAL: database: %v", err)
	}
	defer pool.Close()
	log.Println("INFO: database connected")

	// ── Parse OSM PBF ────────────────────────────────────────────────────────
	log.Printf("INFO: parsing %s ...", *pbfPath)
	start := time.Now()
	result, err := brimporter.ParseBrazilPBF(*pbfPath)
	if err != nil {
		log.Fatalf("FATAL: parse pbf: %v", err)
	}
	log.Printf("INFO: parsed in %s", time.Since(start).Round(time.Second))

	// ── Load DB lookup maps ──────────────────────────────────────────────────
	loader, err := brimporter.NewLoader(ctx, pool)
	if err != nil {
		log.Fatalf("FATAL: build lookups: %v", err)
	}

	// ── Import bairros ───────────────────────────────────────────────────────
	if !*skipBairros {
		log.Printf("INFO: importing %d bairros...", len(result.Bairros))
		if _, err := loader.ImportBairros(ctx, result.Bairros); err != nil {
			log.Fatalf("FATAL: import bairros: %v", err)
		}
	}

	// ── Import logradouros ───────────────────────────────────────────────────
	if !*skipLogradouros {
		log.Printf("INFO: importing %d logradouros...", len(result.Logradouros))
		if err := loader.ImportLogradouros(ctx, result.Logradouros); err != nil {
			log.Fatalf("FATAL: import logradouros: %v", err)
		}
	}

	// ── Import CEPs ──────────────────────────────────────────────────────────
	if !*skipCEPs {
		log.Printf("INFO: importing %d CEPs (from OSM)...", len(result.CEPs))
		if err := loader.ImportCEPs(ctx, result.CEPs); err != nil {
			log.Fatalf("FATAL: import ceps: %v", err)
		}
	}

	log.Printf("INFO: done in %s", time.Since(start).Round(time.Second))
}
