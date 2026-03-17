package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stratologi/atlas/internal/models"
)

const cepTTL = 30 * 24 * time.Hour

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
	cp.created_at, cp.updated_at, cp.viacep_synced_at, cp.source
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

// IsStale returns true if the CEP was never synced or the TTL has expired.
func (r *CEPRepository) IsStale(c *models.CEP) bool {
	if c.ViaCEPSyncedAt == nil {
		return true
	}
	return time.Since(*c.ViaCEPSyncedAt) > cepTTL
}

// UpsertFromViaCEP inserts or updates a CEP record with data from ViaCEP,
// resolving cidade, estado and bairro IDs from existing tables.
func (r *CEPRepository) UpsertFromViaCEP(ctx context.Context, cep, logradouro, bairro, complemento, cidade, uf string) (*models.CEP, error) {
	var cidadeID, estadoID, paisID int
	var bairroID *int

	err := r.db.QueryRow(ctx, `
		SELECT c.id, c.estado_id, e.pais_id
		FROM cidades c
		JOIN estados e ON c.estado_id = e.id
		JOIN paises p ON e.pais_id = p.id
		WHERE LOWER(c.nome) = LOWER($1)
		  AND e.codigo = $2
		  AND p.codigo_iso2 = 'BR'
		LIMIT 1
	`, cidade, uf).Scan(&cidadeID, &estadoID, &paisID)
	if err != nil {
		return nil, fmt.Errorf("cep upsert: cidade não encontrada (%s/%s): %w", cidade, uf, err)
	}

	if bairro != "" {
		var bid int
		err := r.db.QueryRow(ctx, `
			SELECT id FROM bairros
			WHERE LOWER(nome) = LOWER($1) AND cidade_id = $2
			LIMIT 1
		`, bairro, cidadeID).Scan(&bid)
		if err == nil {
			bairroID = &bid
		} else {
			// Cria o bairro automaticamente se não existir
			err = r.db.QueryRow(ctx, `
				INSERT INTO bairros (nome, cidade_id, estado_id, pais_id)
				VALUES ($1, $2, $3, $4)
				ON CONFLICT ON CONSTRAINT uq_bairros_nome_cidade_id DO UPDATE SET nome = EXCLUDED.nome
				RETURNING id
			`, bairro, cidadeID, estadoID, paisID).Scan(&bid)
			if err == nil {
				bairroID = &bid
			}
		}
	}

	now := time.Now()
	var nomeLog *string
	if logradouro != "" {
		nomeLog = &logradouro
	}
	var nomeBairro *string
	if bairro != "" {
		nomeBairro = &bairro
	}
	var comp *string
	if complemento != "" {
		comp = &complemento
	}

	_, err = r.db.Exec(ctx, `
		INSERT INTO ceps (cep, bairro_id, cidade_id, estado_id, pais_id, nome_logradouro, nome_bairro, complemento, source, viacep_synced_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'viacep', $9)
		ON CONFLICT (cep) DO UPDATE SET
			bairro_id        = EXCLUDED.bairro_id,
			cidade_id        = EXCLUDED.cidade_id,
			estado_id        = EXCLUDED.estado_id,
			pais_id          = EXCLUDED.pais_id,
			nome_logradouro  = EXCLUDED.nome_logradouro,
			nome_bairro      = EXCLUDED.nome_bairro,
			complemento      = EXCLUDED.complemento,
			source           = 'viacep',
			viacep_synced_at = EXCLUDED.viacep_synced_at,
			updated_at       = now()
	`, cep, bairroID, cidadeID, estadoID, paisID, nomeLog, nomeBairro, comp, now)
	if err != nil {
		return nil, fmt.Errorf("cep upsert: %w", err)
	}

	return r.GetByCEP(ctx, cep)
}

// --- private scan helpers ---

func scanCEP(row pgx.Row) (*models.CEP, error) {
	c := &models.CEP{}
	err := row.Scan(
		&c.ID, &c.CEP, &c.LogradouroID, &c.BairroID, &c.CidadeID, &c.EstadoID, &c.PaisID,
		&c.NomeLogradouro, &c.NomeBairro, &c.Complemento,
		&c.CidadeNome, &c.EstadoCodigo,
		&c.CreatedAt, &c.UpdatedAt, &c.ViaCEPSyncedAt, &c.Source,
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
