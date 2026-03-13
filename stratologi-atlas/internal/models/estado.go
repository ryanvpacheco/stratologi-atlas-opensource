package models

import "time"

// Estado represents a row in the estados table, optionally joined with paises.
type Estado struct {
	ID        int       `json:"id"`
	PaisID    int       `json:"pais_id"`
	Nome      string    `json:"nome"`
	NomeEn    *string   `json:"nome_en,omitempty"`
	Codigo    *string   `json:"codigo"`
	PaisNome  *string   `json:"pais_nome,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
