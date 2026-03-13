package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stratologi/atlas/internal/models"
)

// BairroRepository handles all database operations for the bairros table.
type BairroRepository struct {
	db *pgxpool.Pool
}

// NewBairroRepository creates a new BairroRepository backed by the given pool.
func NewBairroRepository(db *pgxpool.Pool) *BairroRepository {
	return &BairroRepository{db: db}
}

const bairroColumns = `
	b.id, b.cidade_id, b.estado_id, b.pais_id, b.nome,
	c.nome AS cidade_nome, e.nome AS estado_nome, p.nome_pt AS pais_nome,
	b.created_at, b.updated_at
`

const bairroJoins = `
	FROM bairros b
	LEFT JOIN cidades c ON b.cidade_id = c.id
	LEFT JOIN estados e ON b.estado_id = e.id
	LEFT JOIN paises p  ON b.pais_id  = p.id
`

// ListAll returns a paginated slice of Bairro.
func (r *BairroRepository) ListAll(ctx context.Context, offset, limit int) ([]models.Bairro, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, "SELECT COUNT(*) FROM bairros").Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("bairro count: %w", err)
	}

	query := fmt.Sprintf(`SELECT %s %s ORDER BY b.nome LIMIT $1 OFFSET $2`, bairroColumns, bairroJoins)
	rows, err := r.db.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("bairro list: %w", err)
	}
	defer rows.Close()

	bairros, err := scanBairros(rows)
	return bairros, total, err
}

// GetByID returns a single Bairro. Returns ErrNotFound when id does not exist.
func (r *BairroRepository) GetByID(ctx context.Context, id int) (*models.Bairro, error) {
	query := fmt.Sprintf(`SELECT %s %s WHERE b.id = $1`, bairroColumns, bairroJoins)
	row := r.db.QueryRow(ctx, query, id)
	b, err := scanBairro(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("bairro getbyid: %w", err)
	}
	return b, nil
}

// ListByCidadeID returns a paginated slice of bairros that belong to a city.
func (r *BairroRepository) ListByCidadeID(ctx context.Context, cidadeID, offset, limit int) ([]models.Bairro, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, "SELECT COUNT(*) FROM bairros WHERE cidade_id = $1", cidadeID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("bairro count by cidade: %w", err)
	}

	query := fmt.Sprintf(`SELECT %s %s WHERE b.cidade_id = $1 ORDER BY b.nome LIMIT $2 OFFSET $3`, bairroColumns, bairroJoins)
	rows, err := r.db.Query(ctx, query, cidadeID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("bairro list by cidade: %w", err)
	}
	defer rows.Close()

	bairros, err := scanBairros(rows)
	return bairros, total, err
}

// ListByEstadoID returns a paginated slice of bairros that belong to a state.
func (r *BairroRepository) ListByEstadoID(ctx context.Context, estadoID, offset, limit int) ([]models.Bairro, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, "SELECT COUNT(*) FROM bairros WHERE estado_id = $1", estadoID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("bairro count by estado: %w", err)
	}

	query := fmt.Sprintf(`SELECT %s %s WHERE b.estado_id = $1 ORDER BY b.nome LIMIT $2 OFFSET $3`, bairroColumns, bairroJoins)
	rows, err := r.db.Query(ctx, query, estadoID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("bairro list by estado: %w", err)
	}
	defer rows.Close()

	bairros, err := scanBairros(rows)
	return bairros, total, err
}

// SearchByName performs case-insensitive search on bairro.nome.
func (r *BairroRepository) SearchByName(ctx context.Context, nome string) ([]models.Bairro, error) {
	query := fmt.Sprintf(`SELECT %s %s WHERE b.nome ILIKE $1 ORDER BY b.nome LIMIT 100`, bairroColumns, bairroJoins)
	rows, err := r.db.Query(ctx, query, "%"+nome+"%")
	if err != nil {
		return nil, fmt.Errorf("bairro search: %w", err)
	}
	defer rows.Close()
	return scanBairros(rows)
}

// --- private scan helpers ---

func scanBairro(row pgx.Row) (*models.Bairro, error) {
	b := &models.Bairro{}
	err := row.Scan(
		&b.ID, &b.CidadeID, &b.EstadoID, &b.PaisID, &b.Nome,
		&b.CidadeNome, &b.EstadoNome, &b.PaisNome,
		&b.CreatedAt, &b.UpdatedAt,
	)
	return b, err
}

func scanBairros(rows pgx.Rows) ([]models.Bairro, error) {
	var bairros []models.Bairro
	for rows.Next() {
		b := models.Bairro{}
		if err := rows.Scan(
			&b.ID, &b.CidadeID, &b.EstadoID, &b.PaisID, &b.Nome,
			&b.CidadeNome, &b.EstadoNome, &b.PaisNome,
			&b.CreatedAt, &b.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("bairro row scan: %w", err)
		}
		bairros = append(bairros, b)
	}
	return bairros, rows.Err()
}
