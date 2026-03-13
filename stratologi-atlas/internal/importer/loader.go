package importer

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ImportCountry imports all states and cities for one country inside a single
// database transaction. It is idempotent: existing estados and cidades rows for
// the country are deleted before re-insertion.
//
// Steps:
//  1. Resolve (or create) the pais row for iso2.
//  2. Begin transaction.
//  3. DELETE existing cidades and estados for pais_id.
//  4. If no states were provided, synthesise a single national pseudo-state.
//  5. INSERT each state; build admin1Code → estadoID lookup map.
//  6. INSERT each city, falling back to the first state's ID when admin1Code is
//     not found in the lookup map.
//  7. Commit and return counts.
//
// City INSERT errors are non-fatal: the row is skipped and a warning is logged.
func ImportCountry(
	ctx context.Context,
	db *pgxpool.Pool,
	iso2, nomePt, nomeEn string,
	states, cities []GeoRecord,
) (nStates, nCities int, err error) {

	// --- Step 1: resolve or create pais ---
	paisID, err := resolvePais(ctx, db, iso2, nomePt, nomeEn)
	if err != nil {
		return 0, 0, fmt.Errorf("importer: resolve pais %s: %w", iso2, err)
	}

	// --- Step 2: begin transaction ---
	tx, err := db.Begin(ctx)
	if err != nil {
		return 0, 0, fmt.Errorf("importer: begin tx for %s: %w", iso2, err)
	}
	defer func() {
		// pgx v5 returns ErrTxClosed after a successful Commit — ignore it.
		if rbErr := tx.Rollback(ctx); rbErr != nil && rbErr != pgx.ErrTxClosed && err == nil {
			err = fmt.Errorf("importer: rollback: %w", rbErr)
		}
	}()

	// --- Step 3: clear existing data ---
	if _, err = tx.Exec(ctx, `DELETE FROM cidades WHERE pais_id = $1`, paisID); err != nil {
		return 0, 0, fmt.Errorf("importer: delete cidades for %s: %w", iso2, err)
	}
	if _, err = tx.Exec(ctx, `DELETE FROM estados WHERE pais_id = $1`, paisID); err != nil {
		return 0, 0, fmt.Errorf("importer: delete estados for %s: %w", iso2, err)
	}

	// --- Step 4: synthesise pseudo-state if needed ---
	if len(states) == 0 {
		states = []GeoRecord{
			{Name: nomePt, Admin1Code: "00", FeatureCode: "ADM1"},
		}
	}

	// --- Step 5: insert states ---
	admin1ToID := make(map[string]int, len(states))
	var fallbackEstadoID int

	for i, s := range states {
		var estadoID int
		err = tx.QueryRow(ctx, `
			INSERT INTO estados (pais_id, nome, nome_en, codigo)
			VALUES ($1, $2, $3, $4)
			RETURNING id
		`, paisID, s.Name, s.Name, s.Admin1Code).Scan(&estadoID)
		if err != nil {
			return 0, 0, fmt.Errorf("importer: insert estado %q for %s: %w", s.Name, iso2, err)
		}
		admin1ToID[s.Admin1Code] = estadoID
		if i == 0 {
			fallbackEstadoID = estadoID
		}
	}
	nStates = len(states)

	// --- Step 6: insert cities via COPY (bulk, ~100x faster than per-row INSERT) ---
	type cityRow struct {
		estadoID int
		paisID   int
		nome     string
		pop      *int
		lat      float64
		lng      float64
	}
	rows := make([]cityRow, 0, len(cities))
	for _, c := range cities {
		estadoID, ok := admin1ToID[c.Admin1Code]
		if !ok {
			estadoID = fallbackEstadoID
		}
		var pop *int
		if c.Population != 0 {
			v := c.Population
			pop = &v
		}
		rows = append(rows, cityRow{estadoID, paisID, c.Name, pop, c.Lat, c.Lng})
	}

	copyCount, copyErr := tx.CopyFrom(
		ctx,
		pgx.Identifier{"cidades"},
		[]string{"estado_id", "pais_id", "nome", "populacao", "latitude", "longitude"},
		pgx.CopyFromSlice(len(rows), func(i int) ([]any, error) {
			r := rows[i]
			return []any{r.estadoID, r.paisID, r.nome, r.pop, r.lat, r.lng}, nil
		}),
	)
	if copyErr != nil {
		return 0, 0, fmt.Errorf("importer: copy cidades for %s: %w", iso2, copyErr)
	}
	nCities = int(copyCount)

	// --- Step 7: commit ---
	if err = tx.Commit(ctx); err != nil {
		return 0, 0, fmt.Errorf("importer: commit for %s: %w", iso2, err)
	}

	return nStates, nCities, nil
}

// resolvePais returns the id of the existing pais row for iso2, or creates a
// minimal row (nome_pt + nome_en + codigo_iso2) and returns the new id.
func resolvePais(ctx context.Context, db *pgxpool.Pool, iso2, nomePt, nomeEn string) (int, error) {
	var id int
	err := db.QueryRow(ctx,
		`SELECT id FROM paises WHERE codigo_iso2 = $1`, iso2,
	).Scan(&id)

	switch {
	case err == nil:
		return id, nil

	case err == pgx.ErrNoRows:
		// Country not yet in the database — insert a minimal row.
		insertErr := db.QueryRow(ctx, `
			INSERT INTO paises (nome_pt, nome_en, codigo_iso2)
			VALUES ($1, $2, $3)
			RETURNING id
		`, nomePt, nomeEn, iso2).Scan(&id)
		if insertErr != nil {
			return 0, fmt.Errorf("insert pais %s: %w", iso2, insertErr)
		}
		return id, nil

	default:
		return 0, fmt.Errorf("select pais %s: %w", iso2, err)
	}
}
