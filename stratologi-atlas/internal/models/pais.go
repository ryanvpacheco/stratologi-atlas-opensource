// Package models defines the domain structs that map 1-to-1 with database rows.
package models

import "time"

// Pais represents a row in the paises table.
// JSON tags follow the API contract; db tags are used by the repository layer.
type Pais struct {
	ID             int        `json:"id"`
	NomePt         string     `json:"nome_pt"`
	NomeEn         string     `json:"nome_en"`
	CodigoISO2     *string    `json:"codigo_iso2"`
	CodigoISO3     *string    `json:"codigo_iso3"`
	CodigoTelefone *string    `json:"codigo_telefone"`
	Capital        *string    `json:"capital"`
	Continente     *string    `json:"continente"`
	Moeda          *string    `json:"moeda"`
	Idioma         *string    `json:"idioma"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// PaisResponse is the presentation struct returned to callers.
// The Nome field is resolved from NomePt or NomeEn according to the requested language.
type PaisResponse struct {
	// Unique numeric identifier of the country.
	ID int `json:"id" example:"32"`
	// Localised country name (pt or en depending on the lang parameter).
	Nome string `json:"nome" example:"Brasil"`
	// Country name in Portuguese.
	NomePt string `json:"nome_pt" example:"Brasil"`
	// Country name in English.
	NomeEn string `json:"nome_en" example:"Brazil"`
	// ISO 3166-1 alpha-2 code.
	CodigoISO2 *string `json:"codigo_iso2" example:"BR"`
	// ISO 3166-1 alpha-3 code.
	CodigoISO3 *string `json:"codigo_iso3" example:"BRA"`
	// International dialling prefix (without leading +).
	CodigoTelefone *string `json:"codigo_telefone" example:"55"`
	// Capital city name.
	Capital *string `json:"capital" example:"Brasília"`
	// Continent name.
	Continente *string `json:"continente" example:"América do Sul"`
	// Primary currency code (ISO 4217).
	Moeda *string `json:"moeda" example:"BRL"`
	// Primary official language.
	Idioma *string `json:"idioma" example:"Português"`
	// Record creation timestamp (RFC 3339).
	CreatedAt time.Time `json:"created_at" example:"2024-01-01T00:00:00Z"`
	// Record last-update timestamp (RFC 3339).
	UpdatedAt time.Time `json:"updated_at" example:"2024-01-01T00:00:00Z"`
}

// ToResponse converts a Pais to PaisResponse, setting Nome from the requested language.
// lang must be "pt" or "en"; any other value defaults to "pt".
func (p *Pais) ToResponse(lang string) PaisResponse {
	nome := p.NomePt
	if lang == "en" {
		nome = p.NomeEn
	}
	return PaisResponse{
		ID:             p.ID,
		Nome:           nome,
		NomePt:         p.NomePt,
		NomeEn:         p.NomeEn,
		CodigoISO2:     p.CodigoISO2,
		CodigoISO3:     p.CodigoISO3,
		CodigoTelefone: p.CodigoTelefone,
		Capital:        p.Capital,
		Continente:     p.Continente,
		Moeda:          p.Moeda,
		Idioma:         p.Idioma,
		CreatedAt:      p.CreatedAt,
		UpdatedAt:      p.UpdatedAt,
	}
}
