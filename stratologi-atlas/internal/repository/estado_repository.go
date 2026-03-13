package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stratologi/atlas/internal/models"
)

type EstadoRepository struct {
	db *pgxpool.Pool
}

func NewEstadoRepository(db *pgxpool.Pool) *EstadoRepository {
	return &EstadoRepository{db: db}
}

func (r *EstadoRepository) ListAll(ctx context.Context, nameField string, offset, limit int) ([]models.Estado, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, "SELECT COUNT(*) FROM estados").Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("estado count: %w", err)
	}

	query := fmt.Sprintf(`
		SELECT e.id, e.pais_id, e.nome, e.nome_en, e.codigo, p.%s AS pais_nome,
		       e.created_at, e.updated_at
		FROM estados e
		LEFT JOIN paises p ON e.pais_id = p.id
		ORDER BY e.nome
		LIMIT $1 OFFSET $2
	`, nameField)

	rows, err := r.db.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("estado list query: %w", err)
	}
	defer rows.Close()

	estados, err := scanEstados(rows)
	if err != nil {
		return nil, 0, err
	}
	return estados, total, nil
}

func (r *EstadoRepository) GetByID(ctx context.Context, id int, nameField string) (*models.Estado, error) {
	query := fmt.Sprintf(`
		SELECT e.id, e.pais_id, e.nome, e.nome_en, e.codigo, p.%s AS pais_nome,
		       e.created_at, e.updated_at
		FROM estados e
		LEFT JOIN paises p ON e.pais_id = p.id
		WHERE e.id = $1
	`, nameField)

	row := r.db.QueryRow(ctx, query, id)
	e, err := scanEstado(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("estado getbyid: %w", err)
	}
	return e, nil
}

func (r *EstadoRepository) ListByPaisID(ctx context.Context, paisID int) ([]models.Estado, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, pais_id, nome, nome_en, codigo, NULL::text AS pais_nome,
		       created_at, updated_at
		FROM estados
		WHERE pais_id = $1
		ORDER BY nome
	`, paisID)
	if err != nil {
		return nil, fmt.Errorf("estado list by pais: %w", err)
	}
	defer rows.Close()
	return scanEstados(rows)
}

func (r *EstadoRepository) SearchByName(ctx context.Context, nome, nameField string) ([]models.Estado, error) {
	pattern := "%" + nome + "%"
	query := fmt.Sprintf(`
		SELECT e.id, e.pais_id, e.nome, e.nome_en, e.codigo, p.%s AS pais_nome,
		       e.created_at, e.updated_at
		FROM estados e
		LEFT JOIN paises p ON e.pais_id = p.id
		WHERE e.nome ILIKE $1
		ORDER BY e.nome
	`, nameField)

	rows, err := r.db.Query(ctx, query, pattern)
	if err != nil {
		return nil, fmt.Errorf("estado search: %w", err)
	}
	defer rows.Close()
	return scanEstados(rows)
}

func scanEstado(row pgx.Row) (*models.Estado, error) {
	e := &models.Estado{}
	err := row.Scan(&e.ID, &e.PaisID, &e.Nome, &e.NomeEn, &e.Codigo, &e.PaisNome, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return e, nil
}

func scanEstados(rows pgx.Rows) ([]models.Estado, error) {
	var estados []models.Estado
	for rows.Next() {
		e := models.Estado{}
		if err := rows.Scan(&e.ID, &e.PaisID, &e.Nome, &e.NomeEn, &e.Codigo, &e.PaisNome, &e.CreatedAt, &e.UpdatedAt); err != nil {
			return nil, fmt.Errorf("estado row scan: %w", err)
		}
		estados = append(estados, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("estado rows iteration: %w", err)
	}
	return estados, nil
}
