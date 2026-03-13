// Command importer streams allCountries.txt from GeoNames and imports geographic
// data (states + cities) into the Stratologi Atlas PostgreSQL database.
//
// Usage:
//
//	go run ./cmd/importer [flags]
//	make import file=../allCountries.txt
//
// Flags:
//
//	--file        Path to allCountries.txt (default: ../allCountries.txt relative to cwd)
//	--meta        Path to paises_lista.json (default: scripts/paises_lista.json)
//	--env         Path to .env file (default: .env)
//	--country     Process only this ISO-2 code (default: all Todo items from GitHub Project)
//	--min-cities  Minimum number of cities required to proceed (default: 1)
//	--dry-run     Validate only — skip DB writes and GitHub status updates
//	--verbose     Print warnings for each country
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/stratologi/atlas/internal/config"
	"github.com/stratologi/atlas/internal/database"
	"github.com/stratologi/atlas/internal/importer"
)

// countryMeta holds the fields from paises_lista.json that the importer needs.
type countryMeta struct {
	NomePt string `json:"nome_pt"`
	NomeEn string `json:"nome_en"`
	ISO2   string `json:"iso2"`
}

func main() {
	// --- Flag definitions ---
	fileFlag := flag.String("file", "../allCountries.txt", "path to allCountries.txt from GeoNames")
	metaFlag := flag.String("meta", "scripts/paises_lista.json", "path to paises_lista.json")
	envFlag := flag.String("env", ".env", "path to .env file")
	countryFlag := flag.String("country", "", "import only this ISO-2 country code (empty = all Todo)")
	allFlag := flag.Bool("all", false, "import all countries in paises_lista.json (skips GitHub)")
	minCitiesFlag := flag.Int("min-cities", 1, "minimum number of cities required to import a country")
	dryRunFlag := flag.Bool("dry-run", false, "validate only, skip DB writes and GitHub updates")
	verboseFlag := flag.Bool("verbose", false, "print warnings for each country")
	flag.Parse()

	// --- Load .env ---
	if err := godotenv.Load(*envFlag); err != nil && !os.IsNotExist(err) {
		log.Printf("WARN: could not load .env from %s: %v", *envFlag, err)
	}

	// --- Load paises_lista.json ---
	metaByISO2, metaByNomePt, err := loadCountryMeta(*metaFlag)
	if err != nil {
		log.Fatalf("FATAL: load country meta: %v", err)
	}
	log.Printf("INFO: loaded %d countries from %s", len(metaByISO2), *metaFlag)

	// --- Fetch GitHub Project Todo items ---
	todoByISO2 := make(map[string]importer.ProjectItem)

	// Always attempt to fetch Todo items unless we are in dry-run with an explicit country
	// (dry-run + country still benefits from having the item ID so MarkDone is skipped cleanly).
	items, ghErr := importer.ListTodoItems()
	if ghErr != nil {
		log.Printf("WARN: could not fetch GitHub Project items: %v", ghErr)
	} else {
		for _, item := range items {
			iso2 := extractISO2FromTitle(item.Title, metaByNomePt)
			if iso2 != "" {
				todoByISO2[iso2] = item
			}
		}
		log.Printf("INFO: %d Todo items found in GitHub Project", len(todoByISO2))
	}

	// --- Determine ISO-2 codes to process ---
	var targets []string
	if *countryFlag != "" {
		targets = []string{strings.ToUpper(*countryFlag)}
	} else if *allFlag {
		for iso2 := range metaByISO2 {
			targets = append(targets, iso2)
		}
	} else {
		for iso2 := range todoByISO2 {
			targets = append(targets, iso2)
		}
		if len(targets) == 0 {
			log.Println("INFO: no Todo items found — nothing to import")
			return
		}
	}
	log.Printf("INFO: will process %d country/countries", len(targets))

	// --- Connect to database (skip in dry-run) ---
	var pool *pgxpool.Pool
	if !*dryRunFlag {
		cfg, cfgErr := config.Load()
		if cfgErr != nil {
			log.Fatalf("FATAL: config: %v", cfgErr)
		}
		p, dbErr := database.New(cfg)
		if dbErr != nil {
			log.Fatalf("FATAL: database: %v", dbErr)
		}
		pool = p
		defer pool.Close()
		log.Println("INFO: database connection pool established")
	}

	// --- Stream GeoNames file ---
	log.Printf("INFO: loading GeoNames file: %s", *fileFlag)
	start := time.Now()

	geoData, loadErr := importer.LoadGeoNames(*fileFlag, func(n int) {
		log.Printf("INFO: scanned %d lines (%.1fs elapsed)…", n, time.Since(start).Seconds())
	})
	if loadErr != nil {
		log.Fatalf("FATAL: load GeoNames: %v", loadErr)
	}
	log.Printf("INFO: GeoNames loaded in %.1fs — %d countries with data",
		time.Since(start).Seconds(), len(geoData))

	// --- Process each target ---
	imported, failed, skipped := 0, 0, 0

	for _, iso2 := range targets {
		meta, ok := metaByISO2[iso2]
		if !ok {
			log.Printf("WARN [%s] not found in paises_lista.json — skipping", iso2)
			skipped++
			continue
		}

		records, hasData := geoData[iso2]
		if !hasData {
			log.Printf("WARN [%s] no GeoNames records — skipping (country may be tiny or disputed)", iso2)
			skipped++
			continue
		}

		// --- Validate ---
		vr := importer.Validate(iso2, records, *minCitiesFlag)

		if *verboseFlag && len(vr.Warnings) > 0 {
			for _, w := range vr.Warnings {
				log.Printf("  WARN [%s] %s", iso2, w)
			}
		}

		if !vr.Valid() {
			for _, e := range vr.Errors {
				log.Printf("ERROR [%s] %s — skipping", iso2, e)
			}
			failed++
			continue
		}

		if *dryRunFlag {
			log.Printf("[%s] DRY-RUN OK: %d states, %d cities (would import)",
				iso2, len(vr.States), len(vr.Cities))
			continue
		}

		// --- Import ---
		nStates, nCities, importErr := importer.ImportCountry(
			context.Background(),
			pool,
			iso2,
			meta.NomePt,
			meta.NomeEn,
			vr.States,
			vr.Cities,
		)
		if importErr != nil {
			log.Printf("ERROR [%s] import failed: %v", iso2, importErr)
			failed++
			continue
		}

		log.Printf("[%s] DONE: %d states, %d cities", iso2, nStates, nCities)
		imported++

		// --- Mark Done on GitHub ---
		if item, exists := todoByISO2[iso2]; exists {
			if markErr := importer.MarkDone(item.ID); markErr != nil {
				log.Printf("WARN [%s] could not mark Done on GitHub: %v", iso2, markErr)
			}
		}
	}

	fmt.Printf("\nSummary: imported=%d, failed=%d, skipped=%d\n", imported, failed, skipped)
}

// loadCountryMeta reads paises_lista.json and returns two lookup maps:
//   - byISO2: keyed by upper-case ISO-2 code.
//   - byNomePt: keyed by Portuguese country name (for GitHub title extraction).
func loadCountryMeta(path string) (map[string]countryMeta, map[string]countryMeta, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("read %s: %w", path, err)
	}

	var list []countryMeta
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, nil, fmt.Errorf("parse %s: %w", path, err)
	}

	byISO2 := make(map[string]countryMeta, len(list))
	byNomePt := make(map[string]countryMeta, len(list))
	for _, c := range list {
		byISO2[strings.ToUpper(c.ISO2)] = c
		byNomePt[c.NomePt] = c
	}
	return byISO2, byNomePt, nil
}

// extractISO2FromTitle parses a GitHub issue title of the form
// "[continent] Dados: <nome_pt>" and returns the corresponding ISO-2 code.
// Returns "" if parsing or lookup fails.
func extractISO2FromTitle(title string, metaByNomePt map[string]countryMeta) string {
	const marker = "Dados: "
	idx := strings.Index(title, marker)
	if idx < 0 {
		return ""
	}
	nomePt := strings.TrimSpace(title[idx+len(marker):])
	if m, ok := metaByNomePt[nomePt]; ok {
		return strings.ToUpper(m.ISO2)
	}
	return ""
}
