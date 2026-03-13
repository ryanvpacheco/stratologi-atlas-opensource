// Package repository implements data access logic using raw SQL via pgx.
// Each method maps directly to a single query; no ORM is used.
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stratologi/atlas/internal/models"
)

// ErrNotFound is returned when a requested resource does not exist in the database.
var ErrNotFound = errors.New("resource not found")

// PaisRepository handles all database operations for the paises table.
type PaisRepository struct {
	db *pgxpool.Pool
}

// NewPaisRepository creates a new PaisRepository backed by the given pool.
func NewPaisRepository(db *pgxpool.Pool) *PaisRepository {
	return &PaisRepository{db: db}
}

// ListAll returns a paginated slice of Pais ordered by nome_pt.
// offset and limit must already be validated by the caller.
func (r *PaisRepository) ListAll(ctx context.Context, offset, limit int) ([]models.Pais, int, error) {
	// Count total rows first so the handler can compute total_pages.
	var total int
	if err := r.db.QueryRow(ctx, "SELECT COUNT(*) FROM paises").Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("pais count: %w", err)
	}

	rows, err := r.db.Query(ctx, `
		SELECT id, nome_pt, nome_en, codigo_iso2, codigo_iso3,
		       codigo_telefone, capital, continente, moeda, idioma,
		       created_at, updated_at
		FROM paises
		ORDER BY nome_pt
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("pais list query: %w", err)
	}
	defer rows.Close()

	paises, err := scanPaises(rows)
	if err != nil {
		return nil, 0, err
	}
	return paises, total, nil
}

// GetByID returns a single Pais by primary key.
// Returns ErrNotFound when id does not exist.
func (r *PaisRepository) GetByID(ctx context.Context, id int) (*models.Pais, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id, nome_pt, nome_en, codigo_iso2, codigo_iso3,
		       codigo_telefone, capital, continente, moeda, idioma,
		       created_at, updated_at
		FROM paises
		WHERE id = $1
	`, id)

	p, err := scanPais(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("pais getbyid: %w", err)
	}
	return p, nil
}

// SearchByName performs a case-insensitive search on both nome_pt and nome_en.
// Returns all matching rows without pagination (the result set is bounded by ILIKE selectivity).
func (r *PaisRepository) SearchByName(ctx context.Context, nome string) ([]models.Pais, error) {
	pattern := "%" + nome + "%"
	rows, err := r.db.Query(ctx, `
		SELECT id, nome_pt, nome_en, codigo_iso2, codigo_iso3,
		       codigo_telefone, capital, continente, moeda, idioma,
		       created_at, updated_at
		FROM paises
		WHERE nome_pt ILIKE $1 OR nome_en ILIKE $1
		ORDER BY nome_pt
	`, pattern)
	if err != nil {
		return nil, fmt.Errorf("pais search: %w", err)
	}
	defer rows.Close()
	return scanPaises(rows)
}

// --- private scan helpers ---

func scanPais(row pgx.Row) (*models.Pais, error) {
	p := &models.Pais{}
	err := row.Scan(
		&p.ID, &p.NomePt, &p.NomeEn, &p.CodigoISO2, &p.CodigoISO3,
		&p.CodigoTelefone, &p.Capital, &p.Continente, &p.Moeda, &p.Idioma,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func scanPaises(rows pgx.Rows) ([]models.Pais, error) {
	var paises []models.Pais
	for rows.Next() {
		p := models.Pais{}
		if err := rows.Scan(
			&p.ID, &p.NomePt, &p.NomeEn, &p.CodigoISO2, &p.CodigoISO3,
			&p.CodigoTelefone, &p.Capital, &p.Continente, &p.Moeda, &p.Idioma,
			&p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("pais row scan: %w", err)
		}
		paises = append(paises, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("pais rows iteration: %w", err)
	}
	return paises, nil
}
