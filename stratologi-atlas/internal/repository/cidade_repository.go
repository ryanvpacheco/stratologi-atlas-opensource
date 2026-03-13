package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stratologi/atlas/internal/models"
)

// CidadeRepository handles all database operations for the cidades table.
type CidadeRepository struct {
	db *pgxpool.Pool
}

// NewCidadeRepository creates a new CidadeRepository backed by the given pool.
func NewCidadeRepository(db *pgxpool.Pool) *CidadeRepository {
	return &CidadeRepository{db: db}
}

// listColumns returns the common SELECT column list used in JOIN queries.
// nameField must be "nome_pt" or "nome_en" — validated upstream.
func listColumns(nameField string) string {
	return fmt.Sprintf(`
		c.id, c.estado_id, c.pais_id, c.nome, c.populacao, c.latitude, c.longitude,
		e.nome AS estado_nome, p.%s AS pais_nome,
		c.created_at, c.updated_at
	`, nameField)
}

// ListAll returns a paginated slice of Cidade joined with estado and country names.
func (r *CidadeRepository) ListAll(ctx context.Context, nameField string, offset, limit int) ([]models.Cidade, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, "SELECT COUNT(*) FROM cidades").Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("cidade count: %w", err)
	}

	query := fmt.Sprintf(`
		SELECT %s
		FROM cidades c
		LEFT JOIN estados e ON c.estado_id = e.id
		LEFT JOIN paises p ON c.pais_id = p.id
		ORDER BY c.nome
		LIMIT $1 OFFSET $2
	`, listColumns(nameField))

	rows, err := r.db.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("cidade list query: %w", err)
	}
	defer rows.Close()

	cidades, err := scanCidades(rows)
	if err != nil {
		return nil, 0, err
	}
	return cidades, total, nil
}

// GetByID returns a single Cidade joined with estado and localised country name.
// Returns ErrNotFound when id does not exist.
func (r *CidadeRepository) GetByID(ctx context.Context, id int, nameField string) (*models.Cidade, error) {
	query := fmt.Sprintf(`
		SELECT %s
		FROM cidades c
		LEFT JOIN estados e ON c.estado_id = e.id
		LEFT JOIN paises p ON c.pais_id = p.id
		WHERE c.id = $1
	`, listColumns(nameField))

	row := r.db.QueryRow(ctx, query, id)
	c, err := scanCidade(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("cidade getbyid: %w", err)
	}
	return c, nil
}

// ListByPaisID returns a paginated slice of cidades that belong to the given country.
func (r *CidadeRepository) ListByPaisID(ctx context.Context, paisID int, nameField string, offset, limit int) ([]models.Cidade, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, "SELECT COUNT(*) FROM cidades WHERE pais_id = $1", paisID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("cidade count by pais: %w", err)
	}

	query := fmt.Sprintf(`
		SELECT %s
		FROM cidades c
		LEFT JOIN estados e ON c.estado_id = e.id
		LEFT JOIN paises p ON c.pais_id = p.id
		WHERE c.pais_id = $1
		ORDER BY c.nome
		LIMIT $2 OFFSET $3
	`, listColumns(nameField))

	rows, err := r.db.Query(ctx, query, paisID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("cidade list by pais query: %w", err)
	}
	defer rows.Close()

	cidades, err := scanCidades(rows)
	if err != nil {
		return nil, 0, err
	}
	return cidades, total, nil
}

// ListByEstadoID returns a paginated slice of cidades that belong to the given state.
func (r *CidadeRepository) ListByEstadoID(ctx context.Context, estadoID int, nameField string, offset, limit int) ([]models.Cidade, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, "SELECT COUNT(*) FROM cidades WHERE estado_id = $1", estadoID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("cidade count by estado: %w", err)
	}

	query := fmt.Sprintf(`
		SELECT %s
		FROM cidades c
		LEFT JOIN estados e ON c.estado_id = e.id
		LEFT JOIN paises p ON c.pais_id = p.id
		WHERE c.estado_id = $1
		ORDER BY c.nome
		LIMIT $2 OFFSET $3
	`, listColumns(nameField))

	rows, err := r.db.Query(ctx, query, estadoID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("cidade list by estado query: %w", err)
	}
	defer rows.Close()

	cidades, err := scanCidades(rows)
	if err != nil {
		return nil, 0, err
	}
	return cidades, total, nil
}

// SearchByName performs case-insensitive search on cidade.nome.
func (r *CidadeRepository) SearchByName(ctx context.Context, nome, nameField string) ([]models.Cidade, error) {
	pattern := "%" + nome + "%"
	query := fmt.Sprintf(`
		SELECT %s
		FROM cidades c
		LEFT JOIN estados e ON c.estado_id = e.id
		LEFT JOIN paises p ON c.pais_id = p.id
		WHERE c.nome ILIKE $1
		ORDER BY c.nome
	`, listColumns(nameField))

	rows, err := r.db.Query(ctx, query, pattern)
	if err != nil {
		return nil, fmt.Errorf("cidade search: %w", err)
	}
	defer rows.Close()
	return scanCidades(rows)
}

// --- private scan helpers ---

func scanCidade(row pgx.Row) (*models.Cidade, error) {
	c := &models.Cidade{}
	err := row.Scan(
		&c.ID, &c.EstadoID, &c.PaisID, &c.Nome, &c.Populacao,
		&c.Latitude, &c.Longitude, &c.EstadoNome, &c.PaisNome,
		&c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func scanCidades(rows pgx.Rows) ([]models.Cidade, error) {
	var cidades []models.Cidade
	for rows.Next() {
		c := models.Cidade{}
		if err := rows.Scan(
			&c.ID, &c.EstadoID, &c.PaisID, &c.Nome, &c.Populacao,
			&c.Latitude, &c.Longitude, &c.EstadoNome, &c.PaisNome,
			&c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("cidade row scan: %w", err)
		}
		cidades = append(cidades, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("cidade rows iteration: %w", err)
	}
	return cidades, nil
}
