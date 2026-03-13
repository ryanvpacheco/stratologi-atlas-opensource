package models

import "time"

// Cidade represents a row in the cidades table, optionally joined with estados and paises.
type Cidade struct {
	// Unique numeric identifier of the city.
	ID int `json:"id" example:"3550308"`
	// Foreign key referencing the parent state.
	EstadoID int `json:"estado_id" example:"1098"`
	// Foreign key referencing the parent country.
	PaisID int `json:"pais_id" example:"32"`
	// City name.
	Nome string `json:"nome" example:"São Paulo"`
	// City population (may be null if not available).
	Populacao *int `json:"populacao" example:"12325232"`
	// Geographic latitude in decimal degrees.
	Latitude *float64 `json:"latitude" example:"-23.5505"`
	// Geographic longitude in decimal degrees.
	Longitude *float64 `json:"longitude" example:"-46.6333"`
	// State/province name (present when joined with estados).
	EstadoNome *string `json:"estado_nome,omitempty" example:"São Paulo"`
	// Localised country name (present when joined with paises).
	PaisNome *string `json:"pais_nome,omitempty" example:"Brasil"`
	// Record creation timestamp (RFC 3339).
	CreatedAt time.Time `json:"created_at" example:"2024-01-01T00:00:00Z"`
	// Record last-update timestamp (RFC 3339).
	UpdatedAt time.Time `json:"updated_at" example:"2024-01-01T00:00:00Z"`
}
