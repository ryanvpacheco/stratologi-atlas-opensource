package models

import "time"

// Cidade represents a row in the cidades table, optionally joined with estados and paises.
type Cidade struct {
	ID         int      `json:"id"`
	EstadoID   int      `json:"estado_id"`
	PaisID     int      `json:"pais_id"`
	Nome       string   `json:"nome"`
	Populacao  *int     `json:"populacao"`
	Latitude   *float64 `json:"latitude"`
	Longitude  *float64 `json:"longitude"`
	// EstadoNome is populated when the repository performs a JOIN with estados.
	EstadoNome *string  `json:"estado_nome,omitempty"`
	// PaisNome is populated when the repository performs a JOIN with paises.
	// It will be the localised country name (pt or en) depending on the requested language.
	PaisNome   *string  `json:"pais_nome,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
