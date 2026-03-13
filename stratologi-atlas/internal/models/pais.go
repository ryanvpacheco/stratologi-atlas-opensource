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
	ID             int       `json:"id"`
	Nome           string    `json:"nome"`
	NomePt         string    `json:"nome_pt"`
	NomeEn         string    `json:"nome_en"`
	CodigoISO2     *string   `json:"codigo_iso2"`
	CodigoISO3     *string   `json:"codigo_iso3"`
	CodigoTelefone *string   `json:"codigo_telefone"`
	Capital        *string   `json:"capital"`
	Continente     *string   `json:"continente"`
	Moeda          *string   `json:"moeda"`
	Idioma         *string   `json:"idioma"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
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
