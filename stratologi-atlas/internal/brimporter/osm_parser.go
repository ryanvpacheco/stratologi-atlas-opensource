// Package brimporter handles importing Brazilian geographic data from OpenStreetMap PBF files.
package brimporter

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"strings"

	"github.com/paulmach/osm"
	"github.com/paulmach/osm/osmpbf"
)

// BairroRecord holds raw neighborhood data extracted from OSM.
type BairroRecord struct {
	Nome       string
	CityName   string
	StateName  string
	StateCode  string
}

// LogradouroRecord holds raw street data extracted from OSM.
type LogradouroRecord struct {
	Nome       string
	Tipo       string
	BairroNome string
	CityName   string
	StateName  string
	StateCode  string
	CEP        string
}

// CEPRecord holds raw postal code data extracted from OSM.
type CEPRecord struct {
	CEP            string
	LogradouroNome string
	BairroNome     string
	CityName       string
	StateName      string
	StateCode      string
}

// ParseResult holds all records extracted from the OSM PBF file.
type ParseResult struct {
	Bairros     []BairroRecord
	Logradouros []LogradouroRecord
	CEPs        []CEPRecord
}

var reCEPDigits = regexp.MustCompile(`\d{5}-?\d{3}`)

// ParseBrazilPBF streams the OSM PBF file and extracts bairros, logradouros and CEPs.
func ParseBrazilPBF(pbfPath string) (*ParseResult, error) {
	f, err := os.Open(pbfPath)
	if err != nil {
		return nil, fmt.Errorf("open pbf: %w", err)
	}
	defer f.Close()

	result := &ParseResult{}
	scanner := osmpbf.New(context.Background(), f, 4)
	defer scanner.Close()

	bairroSet := make(map[string]bool)  // deduplicate
	streetSet := make(map[string]bool)  // deduplicate

	var nodes, ways int64
	for scanner.Scan() {
		obj := scanner.Object()

		switch o := obj.(type) {
		case *osm.Node:
			nodes++
			place := o.Tags.Find("place")
			if place == "suburb" || place == "neighbourhood" || place == "quarter" {
				nome := o.Tags.Find("name")
				if nome == "" {
					continue
				}
				city := firstNonEmpty(
					o.Tags.Find("addr:city"),
					o.Tags.Find("is_in:city"),
					o.Tags.Find("is_in"),
				)
				state := o.Tags.Find("addr:state")
				key := nome + "|" + city + "|" + state
				if !bairroSet[key] {
					bairroSet[key] = true
					result.Bairros = append(result.Bairros, BairroRecord{
						Nome:      nome,
						CityName:  city,
						StateCode: state,
					})
				}
			}

			// CEP nodes (individual addresses)
			cep := cleanCEP(o.Tags.Find("addr:postcode"))
			if cep != "" {
				result.CEPs = append(result.CEPs, CEPRecord{
					CEP:            cep,
					LogradouroNome: o.Tags.Find("addr:street"),
					BairroNome:     firstNonEmpty(o.Tags.Find("addr:suburb"), o.Tags.Find("addr:neighbourhood")),
					CityName:       o.Tags.Find("addr:city"),
					StateCode:      o.Tags.Find("addr:state"),
				})
			}

		case *osm.Way:
			ways++
			tags := o.Tags

			// Streets: any named highway
			highway := tags.Find("highway")
			name := tags.Find("name")
			if highway != "" && name != "" && isUsableHighway(highway) {
				city := firstNonEmpty(tags.Find("addr:city"), tags.Find("is_in:city"))
				state := tags.Find("addr:state")
				tipo, nome := splitStreetName(name)
				key := nome + "|" + city + "|" + state
				if !streetSet[key] {
					streetSet[key] = true
					cep := cleanCEP(tags.Find("addr:postcode"))
					result.Logradouros = append(result.Logradouros, LogradouroRecord{
						Nome:       nome,
						Tipo:       tipo,
						BairroNome: firstNonEmpty(tags.Find("addr:suburb"), tags.Find("addr:neighbourhood")),
						CityName:   city,
						StateCode:  state,
						CEP:        cep,
					})
				}
			}

			// Neighborhood boundaries
			place := tags.Find("place")
			if (place == "suburb" || place == "neighbourhood" || place == "quarter") && name != "" {
				city := firstNonEmpty(tags.Find("addr:city"), tags.Find("is_in:city"))
				state := tags.Find("addr:state")
				key := name + "|" + city + "|" + state
				if !bairroSet[key] {
					bairroSet[key] = true
					result.Bairros = append(result.Bairros, BairroRecord{
						Nome:      name,
						CityName:  city,
						StateCode: state,
					})
				}
			}
		}
	}

	if err := scanner.Err(); err != nil && err != io.EOF {
		return nil, fmt.Errorf("pbf scan: %w", err)
	}

	log.Printf("OSM parsed: %d nodes, %d ways → %d bairros, %d logradouros, %d CEPs",
		nodes, ways, len(result.Bairros), len(result.Logradouros), len(result.CEPs))

	return result, nil
}

// isUsableHighway filters out non-addressable highway types.
func isUsableHighway(h string) bool {
	switch h {
	case "motorway", "motorway_link", "trunk_link",
		"construction", "proposed", "abandoned",
		"footway", "cycleway", "path", "steps",
		"service", "track", "raceway":
		return false
	}
	return true
}

// splitStreetName splits "Avenida Paulista" into tipo="Avenida", nome="Paulista".
// If no known prefix is found, returns tipo="" and the full name.
func splitStreetName(full string) (tipo, nome string) {
	prefixes := []string{
		"Avenida", "Av.", "Rua", "R.", "Rodovia", "Rod.",
		"Travessa", "Tv.", "Alameda", "Al.",
		"Praça", "Pça.", "Estrada", "Est.", "Via", "Viela",
		"Largo", "Ladeira", "Beco", "Boulevard", "Blvd.",
		"Jardim", "Parque", "Condomínio",
	}
	for _, p := range prefixes {
		if strings.HasPrefix(full, p+" ") {
			return p, strings.TrimPrefix(full, p+" ")
		}
	}
	return "", full
}

// cleanCEP strips non-digits and validates length.
func cleanCEP(raw string) string {
	match := reCEPDigits.FindString(raw)
	if match == "" {
		return ""
	}
	digits := regexp.MustCompile(`\d`).FindAllString(match, -1)
	if len(digits) != 8 {
		return ""
	}
	return strings.Join(digits, "")
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
