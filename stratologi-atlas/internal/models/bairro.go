package models

import "time"

// Bairro represents a row in the bairros table.
type Bairro struct {
	// Unique numeric identifier of the neighborhood.
	ID int `json:"id" example:"1"`
	// Foreign key referencing the parent city.
	CidadeID int `json:"cidade_id" example:"100"`
	// Foreign key referencing the parent state.
	EstadoID int `json:"estado_id" example:"10"`
	// Foreign key referencing the parent country.
	PaisID int `json:"pais_id" example:"32"`
	// Neighborhood name.
	Nome string `json:"nome" example:"Vila Madalena"`
	// City name (present when joined with cidades).
	CidadeNome *string `json:"cidade_nome,omitempty" example:"São Paulo"`
	// State name (present when joined with estados).
	EstadoNome *string `json:"estado_nome,omitempty" example:"São Paulo"`
	// Country name (present when joined with paises).
	PaisNome *string `json:"pais_nome,omitempty" example:"Brasil"`
	// Record creation timestamp (RFC 3339).
	CreatedAt time.Time `json:"created_at" example:"2024-01-01T00:00:00Z"`
	// Record last-update timestamp (RFC 3339).
	UpdatedAt time.Time `json:"updated_at" example:"2024-01-01T00:00:00Z"`
}
