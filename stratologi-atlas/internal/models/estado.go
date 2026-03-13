package models

import "time"

// Estado represents a row in the estados table, optionally joined with paises.
type Estado struct {
	ID        int       `json:"id"`
	PaisID    int       `json:"pais_id"`
	Nome      string    `json:"nome"`
	Codigo    *string   `json:"codigo"`
	// PaisNome is populated when the repository performs a JOIN with paises.
	// It will be the localised country name (pt or en) depending on the requested language.
	PaisNome  *string   `json:"pais_nome,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
