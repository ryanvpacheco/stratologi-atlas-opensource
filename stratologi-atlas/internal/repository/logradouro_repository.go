package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stratologi/atlas/internal/models"
)

// LogradouroRepository handles all database operations for the logradouros table.
type LogradouroRepository struct {
	db *pgxpool.Pool
}

// NewLogradouroRepository creates a new LogradouroRepository backed by the given pool.
func NewLogradouroRepository(db *pgxpool.Pool) *LogradouroRepository {
	return &LogradouroRepository{db: db}
}

const logradouroColumns = `
	l.id, l.bairro_id, l.cidade_id, l.estado_id, l.pais_id, l.tipo, l.nome,
	b.nome AS bairro_nome, c.nome AS cidade_nome, e.nome AS estado_nome,
	l.created_at, l.updated_at
`

const logradouroJoins = `
	FROM logradouros l
	LEFT JOIN bairros b  ON l.bairro_id  = b.id
	LEFT JOIN cidades c  ON l.cidade_id  = c.id
	LEFT JOIN estados e  ON l.estado_id  = e.id
`

// ListAll returns a paginated slice of Logradouro.
func (r *LogradouroRepository) ListAll(ctx context.Context, offset, limit int) ([]models.Logradouro, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, "SELECT COUNT(*) FROM logradouros").Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("logradouro count: %w", err)
	}

	query := fmt.Sprintf(`SELECT %s %s ORDER BY l.nome LIMIT $1 OFFSET $2`, logradouroColumns, logradouroJoins)
	rows, err := r.db.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("logradouro list: %w", err)
	}
	defer rows.Close()

	logradouros, err := scanLogradouros(rows)
	return logradouros, total, err
}

// GetByID returns a single Logradouro. Returns ErrNotFound when id does not exist.
func (r *LogradouroRepository) GetByID(ctx context.Context, id int) (*models.Logradouro, error) {
	query := fmt.Sprintf(`SELECT %s %s WHERE l.id = $1`, logradouroColumns, logradouroJoins)
	row := r.db.QueryRow(ctx, query, id)
	l, err := scanLogradouro(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("logradouro getbyid: %w", err)
	}
	return l, nil
}

// ListByBairroID returns a paginated slice of logradouros that belong to a neighborhood.
func (r *LogradouroRepository) ListByBairroID(ctx context.Context, bairroID, offset, limit int) ([]models.Logradouro, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, "SELECT COUNT(*) FROM logradouros WHERE bairro_id = $1", bairroID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("logradouro count by bairro: %w", err)
	}

	query := fmt.Sprintf(`SELECT %s %s WHERE l.bairro_id = $1 ORDER BY l.nome LIMIT $2 OFFSET $3`, logradouroColumns, logradouroJoins)
	rows, err := r.db.Query(ctx, query, bairroID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("logradouro list by bairro: %w", err)
	}
	defer rows.Close()

	logradouros, err := scanLogradouros(rows)
	return logradouros, total, err
}

// ListByCidadeID returns a paginated slice of logradouros that belong to a city.
func (r *LogradouroRepository) ListByCidadeID(ctx context.Context, cidadeID, offset, limit int) ([]models.Logradouro, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, "SELECT COUNT(*) FROM logradouros WHERE cidade_id = $1", cidadeID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("logradouro count by cidade: %w", err)
	}

	query := fmt.Sprintf(`SELECT %s %s WHERE l.cidade_id = $1 ORDER BY l.nome LIMIT $2 OFFSET $3`, logradouroColumns, logradouroJoins)
	rows, err := r.db.Query(ctx, query, cidadeID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("logradouro list by cidade: %w", err)
	}
	defer rows.Close()

	logradouros, err := scanLogradouros(rows)
	return logradouros, total, err
}

// SearchByName performs case-insensitive search on logradouro.nome.
func (r *LogradouroRepository) SearchByName(ctx context.Context, nome string) ([]models.Logradouro, error) {
	query := fmt.Sprintf(`SELECT %s %s WHERE l.nome ILIKE $1 ORDER BY l.nome LIMIT 100`, logradouroColumns, logradouroJoins)
	rows, err := r.db.Query(ctx, query, "%"+nome+"%")
	if err != nil {
		return nil, fmt.Errorf("logradouro search: %w", err)
	}
	defer rows.Close()
	return scanLogradouros(rows)
}

// --- private scan helpers ---

func scanLogradouro(row pgx.Row) (*models.Logradouro, error) {
	l := &models.Logradouro{}
	err := row.Scan(
		&l.ID, &l.BairroID, &l.CidadeID, &l.EstadoID, &l.PaisID, &l.Tipo, &l.Nome,
		&l.BairroNome, &l.CidadeNome, &l.EstadoNome,
		&l.CreatedAt, &l.UpdatedAt,
	)
	return l, err
}

func scanLogradouros(rows pgx.Rows) ([]models.Logradouro, error) {
	var logradouros []models.Logradouro
	for rows.Next() {
		l := models.Logradouro{}
		if err := rows.Scan(
			&l.ID, &l.BairroID, &l.CidadeID, &l.EstadoID, &l.PaisID, &l.Tipo, &l.Nome,
			&l.BairroNome, &l.CidadeNome, &l.EstadoNome,
			&l.CreatedAt, &l.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("logradouro row scan: %w", err)
		}
		logradouros = append(logradouros, l)
	}
	return logradouros, rows.Err()
}
