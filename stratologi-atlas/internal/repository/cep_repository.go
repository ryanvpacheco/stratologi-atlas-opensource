package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stratologi/atlas/internal/models"
)

// CEPRepository handles all database operations for the ceps table.
type CEPRepository struct {
	db *pgxpool.Pool
}

// NewCEPRepository creates a new CEPRepository backed by the given pool.
func NewCEPRepository(db *pgxpool.Pool) *CEPRepository {
	return &CEPRepository{db: db}
}

const cepColumns = `
	cp.id, cp.cep, cp.logradouro_id, cp.bairro_id, cp.cidade_id, cp.estado_id, cp.pais_id,
	cp.nome_logradouro, cp.nome_bairro, cp.complemento,
	c.nome AS cidade_nome, e.codigo AS estado_codigo,
	cp.created_at, cp.updated_at
`

const cepJoins = `
	FROM ceps cp
	LEFT JOIN cidades c ON cp.cidade_id = c.id
	LEFT JOIN estados e ON cp.estado_id = e.id
`

// GetByCEP returns a single CEP record by its 8-digit code.
// Returns ErrNotFound when the code does not exist.
func (r *CEPRepository) GetByCEP(ctx context.Context, cep string) (*models.CEP, error) {
	query := fmt.Sprintf(`SELECT %s %s WHERE cp.cep = $1`, cepColumns, cepJoins)
	row := r.db.QueryRow(ctx, query, cep)
	c, err := scanCEP(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("cep getbycep: %w", err)
	}
	return c, nil
}

// GetByID returns a single CEP record by its numeric ID.
func (r *CEPRepository) GetByID(ctx context.Context, id int) (*models.CEP, error) {
	query := fmt.Sprintf(`SELECT %s %s WHERE cp.id = $1`, cepColumns, cepJoins)
	row := r.db.QueryRow(ctx, query, id)
	c, err := scanCEP(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("cep getbyid: %w", err)
	}
	return c, nil
}

// ListByCidadeID returns a paginated slice of CEPs that belong to a city.
func (r *CEPRepository) ListByCidadeID(ctx context.Context, cidadeID, offset, limit int) ([]models.CEP, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, "SELECT COUNT(*) FROM ceps WHERE cidade_id = $1", cidadeID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("cep count by cidade: %w", err)
	}

	query := fmt.Sprintf(`SELECT %s %s WHERE cp.cidade_id = $1 ORDER BY cp.cep LIMIT $2 OFFSET $3`, cepColumns, cepJoins)
	rows, err := r.db.Query(ctx, query, cidadeID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("cep list by cidade: %w", err)
	}
	defer rows.Close()

	ceps, err := scanCEPs(rows)
	return ceps, total, err
}

// ListByBairroID returns a paginated slice of CEPs that belong to a neighborhood.
func (r *CEPRepository) ListByBairroID(ctx context.Context, bairroID, offset, limit int) ([]models.CEP, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, "SELECT COUNT(*) FROM ceps WHERE bairro_id = $1", bairroID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("cep count by bairro: %w", err)
	}

	query := fmt.Sprintf(`SELECT %s %s WHERE cp.bairro_id = $1 ORDER BY cp.cep LIMIT $2 OFFSET $3`, cepColumns, cepJoins)
	rows, err := r.db.Query(ctx, query, bairroID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("cep list by bairro: %w", err)
	}
	defer rows.Close()

	ceps, err := scanCEPs(rows)
	return ceps, total, err
}

// --- private scan helpers ---

func scanCEP(row pgx.Row) (*models.CEP, error) {
	c := &models.CEP{}
	err := row.Scan(
		&c.ID, &c.CEP, &c.LogradouroID, &c.BairroID, &c.CidadeID, &c.EstadoID, &c.PaisID,
		&c.NomeLogradouro, &c.NomeBairro, &c.Complemento,
		&c.CidadeNome, &c.EstadoCodigo,
		&c.CreatedAt, &c.UpdatedAt,
	)
	return c, err
}

func scanCEPs(rows pgx.Rows) ([]models.CEP, error) {
	var ceps []models.CEP
	for rows.Next() {
		c := models.CEP{}
		if err := rows.Scan(
			&c.ID, &c.CEP, &c.LogradouroID, &c.BairroID, &c.CidadeID, &c.EstadoID, &c.PaisID,
			&c.NomeLogradouro, &c.NomeBairro, &c.Complemento,
			&c.CidadeNome, &c.EstadoCodigo,
			&c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("cep row scan: %w", err)
		}
		ceps = append(ceps, c)
	}
	return ceps, rows.Err()
}
