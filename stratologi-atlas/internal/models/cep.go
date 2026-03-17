package models

import "time"

// CEP represents a row in the ceps table.
type CEP struct {
	// Unique numeric identifier.
	ID int `json:"id" example:"1"`
	// 8-digit postal code (without hyphen).
	CEP string `json:"cep" example:"01310100"`
	// Foreign key referencing the associated street (nullable).
	LogradouroID *int `json:"logradouro_id,omitempty" example:"1"`
	// Foreign key referencing the associated neighborhood (nullable).
	BairroID *int `json:"bairro_id,omitempty" example:"1"`
	// Foreign key referencing the city.
	CidadeID int `json:"cidade_id" example:"100"`
	// Foreign key referencing the state.
	EstadoID int `json:"estado_id" example:"10"`
	// Foreign key referencing the country.
	PaisID int `json:"pais_id" example:"32"`
	// Street name associated with this CEP.
	NomeLogradouro *string `json:"logradouro,omitempty" example:"Avenida Paulista"`
	// Neighborhood name associated with this CEP.
	NomeBairro *string `json:"bairro,omitempty" example:"Bela Vista"`
	// Additional address info (e.g. range, floor).
	Complemento *string `json:"complemento,omitempty" example:"de 1 a 610 - lado par"`
	// City name (present when joined).
	CidadeNome *string `json:"cidade,omitempty" example:"São Paulo"`
	// State code (present when joined).
	EstadoCodigo *string `json:"estado,omitempty" example:"SP"`
	// Record creation timestamp (RFC 3339).
	CreatedAt time.Time `json:"created_at" example:"2024-01-01T00:00:00Z"`
	// Record last-update timestamp (RFC 3339).
	UpdatedAt time.Time `json:"updated_at" example:"2024-01-01T00:00:00Z"`
	// Timestamp of last ViaCEP sync (nil if never synced).
	ViaCEPSyncedAt *time.Time `json:"viacep_synced_at,omitempty"`
	// Source of the data (viacep, osm).
	Source *string `json:"source,omitempty"`
}
