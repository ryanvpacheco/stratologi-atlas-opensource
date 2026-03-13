package models

import "time"

// Estado represents a row in the estados table, optionally joined with paises.
type Estado struct {
	// Unique numeric identifier of the state.
	ID int `json:"id" example:"1098"`
	// Foreign key referencing the parent country.
	PaisID int `json:"pais_id" example:"32"`
	// State/province name in Portuguese.
	Nome string `json:"nome" example:"São Paulo"`
	// State/province name in English (omitted when not requested).
	NomeEn *string `json:"nome_en,omitempty" example:"São Paulo"`
	// State/province abbreviation code (e.g. "SP").
	Codigo *string `json:"codigo" example:"SP"`
	// Localised country name (present when joined with paises).
	PaisNome *string `json:"pais_nome,omitempty" example:"Brasil"`
	// Record creation timestamp (RFC 3339).
	CreatedAt time.Time `json:"created_at" example:"2024-01-01T00:00:00Z"`
	// Record last-update timestamp (RFC 3339).
	UpdatedAt time.Time `json:"updated_at" example:"2024-01-01T00:00:00Z"`
}
