package models

import "time"

// Logradouro represents a row in the logradouros table.
type Logradouro struct {
	// Unique numeric identifier of the street.
	ID int `json:"id" example:"1"`
	// Foreign key referencing the parent neighborhood (nullable).
	BairroID *int `json:"bairro_id,omitempty" example:"1"`
	// Foreign key referencing the parent city.
	CidadeID int `json:"cidade_id" example:"100"`
	// Foreign key referencing the parent state.
	EstadoID int `json:"estado_id" example:"10"`
	// Foreign key referencing the parent country.
	PaisID int `json:"pais_id" example:"32"`
	// Street type (e.g. Rua, Avenida, Travessa).
	Tipo *string `json:"tipo,omitempty" example:"Avenida"`
	// Street name.
	Nome string `json:"nome" example:"Paulista"`
	// Neighborhood name (present when joined with bairros).
	BairroNome *string `json:"bairro_nome,omitempty" example:"Bela Vista"`
	// City name (present when joined with cidades).
	CidadeNome *string `json:"cidade_nome,omitempty" example:"São Paulo"`
	// State name (present when joined with estados).
	EstadoNome *string `json:"estado_nome,omitempty" example:"São Paulo"`
	// Record creation timestamp (RFC 3339).
	CreatedAt time.Time `json:"created_at" example:"2024-01-01T00:00:00Z"`
	// Record last-update timestamp (RFC 3339).
	UpdatedAt time.Time `json:"updated_at" example:"2024-01-01T00:00:00Z"`
}
