// Package importer implements the GeoNames data import pipeline for Stratologi Atlas.
// It streams the allCountries.txt TSV file (1.7 GB, ~13.4 M lines) in a single pass,
// groups records by ISO-2 country code and exposes them for validation and DB insertion.
package importer

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// GeoRecord holds the fields we care about from a GeoNames TSV row.
// FeatureCode distinguishes state-level records ("ADM1") from city-level ones
// ("PPL", "PPLC", "PPLA", "PPLA2", …).
type GeoRecord struct {
	// Name is the primary UTF-8 name from column 1.
	Name string
	// CountryCode is the ISO-3166-1 alpha-2 code from column 8.
	CountryCode string
	// Admin1Code is the first-level administrative division code from column 10.
	// Used to map cities to their parent state.
	Admin1Code string
	// Lat is the decimal latitude from column 4.
	Lat float64
	// Lng is the decimal longitude from column 5.
	Lng float64
	// Population is the integer population from column 14 (0 if unavailable).
	Population int
	// FeatureCode is the GeoNames feature code from column 7 (e.g. "ADM1", "PPLC").
	FeatureCode string
}

// LoadGeoNames streams filePath once and returns a map keyed by ISO-2 country code.
// Each value is a slice of GeoRecord containing only:
//   - Feature class A, feature code ADM1  → first-level administrative divisions (states).
//   - Feature class P (any feature code)  → populated places (cities).
//
// The progress callback is invoked every 500 000 lines so callers can log progress
// without paying the cost of a syscall per line.
func LoadGeoNames(filePath string, progress func(n int)) (map[string][]GeoRecord, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("geonames: open %s: %w", filePath, err)
	}
	defer f.Close()

	// 2 MB scanner buffer — some GeoNames rows contain very long alternate-name lists.
	const bufSize = 2 * 1024 * 1024
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, bufSize), bufSize)

	result := make(map[string][]GeoRecord)
	lineNo := 0

	for scanner.Scan() {
		lineNo++
		if progress != nil && lineNo%500_000 == 0 {
			progress(lineNo)
		}

		line := scanner.Text()
		if line == "" || line[0] == '#' {
			continue
		}

		fields := strings.Split(line, "\t")
		if len(fields) < 15 {
			// Malformed row — skip silently.
			continue
		}

		featureClass := fields[6]
		featureCode := fields[7]

		// We only care about ADM1 (states) and inhabited populated places (P class).
		// Excluded P codes:
		//   PPLQ = abandoned place, PPLW = destroyed place, PPLH = historical (extinct),
		//   PPLX = section/neighborhood (sub-city granularity, very noisy for IN/CN).
		keep := false
		switch featureClass {
		case "A":
			keep = featureCode == "ADM1"
		case "P":
			switch featureCode {
			case "PPLQ", "PPLW", "PPLH", "PPLX":
				keep = false
			default:
				keep = true
			}
		}
		if !keep {
			continue
		}

		name := strings.TrimSpace(fields[1])
		if name == "" {
			continue
		}

		countryCode := strings.TrimSpace(fields[8])
		if countryCode == "" {
			continue
		}

		lat, _ := strconv.ParseFloat(strings.TrimSpace(fields[4]), 64)
		lng, _ := strconv.ParseFloat(strings.TrimSpace(fields[5]), 64)
		pop, _ := strconv.Atoi(strings.TrimSpace(fields[14]))

		rec := GeoRecord{
			Name:        name,
			CountryCode: countryCode,
			Admin1Code:  strings.TrimSpace(fields[10]),
			Lat:         lat,
			Lng:         lng,
			Population:  pop,
			FeatureCode: featureCode,
		}

		result[countryCode] = append(result[countryCode], rec)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("geonames: scan error at line %d: %w", lineNo, err)
	}

	return result, nil
}
