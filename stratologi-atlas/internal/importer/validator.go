package importer

import "fmt"

// ValidationResult holds the outcome of validating a country's GeoNames records.
// Errors are fatal (the country must be skipped); Warnings are informational.
type ValidationResult struct {
	// CountryCode is the ISO-2 code being validated.
	CountryCode string
	// States contains ADM1 records that passed validation.
	States []GeoRecord
	// Cities contains populated-place records that passed coordinate validation.
	Cities []GeoRecord
	// Errors lists fatal problems that prevent import of this country.
	Errors []string
	// Warnings lists non-fatal anomalies logged at verbose level.
	Warnings []string
}

// Valid returns true when there are no fatal errors for this country.
func (v *ValidationResult) Valid() bool {
	return len(v.Errors) == 0
}

// Validate splits records into states and cities, applies coordinate checks and
// enforces the minCities threshold.
//
// Rules applied (in order):
//  1. Records with empty names are dropped silently.
//  2. City records with coordinates outside valid ranges are dropped with a Warning.
//  3. ADM1 records with invalid coordinates keep the state but emit a Warning.
//  4. If no ADM1 records survive, a Warning is added — the caller will synthesise
//     a single national pseudo-state so that cities have somewhere to belong.
//  5. If the surviving city count is below minCities, an Error is added.
func Validate(countryCode string, records []GeoRecord, minCities int) ValidationResult {
	result := ValidationResult{CountryCode: countryCode}

	for _, r := range records {
		if r.Name == "" {
			continue
		}

		if r.FeatureCode == "ADM1" {
			// State-level record.
			if !validCoords(r.Lat, r.Lng) {
				result.Warnings = append(result.Warnings,
					fmt.Sprintf("ADM1 %q (admin1=%s) has invalid coords (%.4f, %.4f) — included without coordinates",
						r.Name, r.Admin1Code, r.Lat, r.Lng))
			}
			result.States = append(result.States, r)
		} else {
			// City / populated-place record.
			if !validCoords(r.Lat, r.Lng) {
				result.Warnings = append(result.Warnings,
					fmt.Sprintf("city %q has invalid coords (%.4f, %.4f) — skipped",
						r.Name, r.Lat, r.Lng))
				continue
			}
			result.Cities = append(result.Cities, r)
		}
	}

	if len(result.States) == 0 {
		result.Warnings = append(result.Warnings,
			"no ADM1 records found — will create a single national state")
	}

	if len(result.Cities) < minCities {
		result.Errors = append(result.Errors,
			fmt.Sprintf("only %d city records (minimum required: %d)", len(result.Cities), minCities))
	}

	return result
}

// validCoords returns true when lat is in [-90, 90] and lng is in [-180, 180].
// GeoNames occasionally emits zero-value coordinates for unknown locations;
// we treat (0, 0) as valid because it is a legitimate point (Gulf of Guinea).
func validCoords(lat, lng float64) bool {
	return lat >= -90 && lat <= 90 && lng >= -180 && lng <= 180
}
