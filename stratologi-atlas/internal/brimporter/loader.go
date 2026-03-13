package brimporter

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// cityKey is used to index cidade records by name+state.
type cityKey struct{ nome, estado string }

// Loader imports bairros, logradouros, and CEPs into PostgreSQL.
type Loader struct {
	db *pgxpool.Pool

	// In-memory lookup maps built once from the DB.
	cidadeMap map[cityKey]cityIDs
	estadoMap map[string]int // estado code → id
	bairroMap map[bairroKey]int
}

type cityIDs struct {
	cidadeID int
	estadoID int
	paisID   int
}

type bairroKey struct{ nome, cidadeNome, estadoCodigo string }

// NewLoader creates a Loader and pre-loads city/state lookup maps.
func NewLoader(ctx context.Context, db *pgxpool.Pool) (*Loader, error) {
	l := &Loader{db: db}
	if err := l.buildLookups(ctx); err != nil {
		return nil, err
	}
	return l, nil
}

func (l *Loader) buildLookups(ctx context.Context) error {
	// Load estados: code → id
	rows, err := l.db.Query(ctx, "SELECT id, UPPER(codigo) FROM estados")
	if err != nil {
		return fmt.Errorf("load estados: %w", err)
	}
	l.estadoMap = make(map[string]int)
	for rows.Next() {
		var id int
		var code string
		if err := rows.Scan(&id, &code); err != nil {
			return err
		}
		l.estadoMap[code] = id
	}
	rows.Close()

	// Load cidades: (lower(nome), upper(estado.codigo)) → {cidade_id, estado_id, pais_id}
	rows2, err := l.db.Query(ctx, `
		SELECT c.id, c.pais_id, c.estado_id, LOWER(c.nome), UPPER(e.codigo)
		FROM cidades c
		JOIN estados e ON c.estado_id = e.id
		WHERE c.pais_id = (SELECT id FROM paises WHERE codigo_iso2 = 'BR')
	`)
	if err != nil {
		return fmt.Errorf("load cidades: %w", err)
	}
	l.cidadeMap = make(map[cityKey]cityIDs)
	for rows2.Next() {
		var cidadeID, paisID, estadoID int
		var nome, estadoCod string
		if err := rows2.Scan(&cidadeID, &paisID, &estadoID, &nome, &estadoCod); err != nil {
			return err
		}
		l.cidadeMap[cityKey{nome, estadoCod}] = cityIDs{cidadeID, estadoID, paisID}
	}
	rows2.Close()

	log.Printf("Lookups: %d estados, %d cidades BR carregados", len(l.estadoMap), len(l.cidadeMap))
	return nil
}

// resolveCity returns cityIDs for a given OSM city+state combination.
func (l *Loader) resolveCity(cityName, stateCode string) (cityIDs, bool) {
	key := cityKey{strings.ToLower(cityName), strings.ToUpper(stateCode)}
	ids, ok := l.cidadeMap[key]
	return ids, ok
}

// ImportBairros bulk-inserts bairros and returns a map nome+cidade+estado → bairro_id.
func (l *Loader) ImportBairros(ctx context.Context, records []BairroRecord) (map[bairroKey]int, error) {
	type row struct {
		cidadeID int
		estadoID int
		paisID   int
		nome     string
	}

	var rows []row
	skipped := 0
	for _, r := range records {
		ids, ok := l.resolveCity(r.CityName, r.StateCode)
		if !ok {
			skipped++
			continue
		}
		rows = append(rows, row{ids.cidadeID, ids.estadoID, ids.paisID, r.Nome})
	}

	if len(rows) == 0 {
		log.Printf("Bairros: 0 inseridos, %d sem cidade correspondente", skipped)
		return nil, nil
	}

	// COPY bulk insert
	count, err := l.db.CopyFrom(ctx,
		pgx.Identifier{"bairros"},
		[]string{"cidade_id", "estado_id", "pais_id", "nome"},
		pgx.CopyFromSlice(len(rows), func(i int) ([]any, error) {
			r := rows[i]
			return []any{r.cidadeID, r.estadoID, r.paisID, r.nome}, nil
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("copy bairros: %w", err)
	}
	log.Printf("Bairros: %d inseridos, %d sem cidade correspondente", count, skipped)

	// Build bairroMap for use when linking logradouros/CEPs
	bairroRows, err := l.db.Query(ctx, `
		SELECT b.id, LOWER(b.nome), LOWER(c.nome), UPPER(e.codigo)
		FROM bairros b
		JOIN cidades c ON b.cidade_id = c.id
		JOIN estados e ON b.estado_id = e.id
	`)
	if err != nil {
		return nil, fmt.Errorf("reload bairros: %w", err)
	}
	bMap := make(map[bairroKey]int)
	for bairroRows.Next() {
		var id int
		var nome, cidadeNome, estadoCod string
		if err := bairroRows.Scan(&id, &nome, &cidadeNome, &estadoCod); err != nil {
			return nil, err
		}
		bMap[bairroKey{nome, cidadeNome, estadoCod}] = id
	}
	bairroRows.Close()
	l.bairroMap = bMap
	return bMap, nil
}

// ImportLogradouros bulk-inserts logradouros.
func (l *Loader) ImportLogradouros(ctx context.Context, records []LogradouroRecord) error {
	type row struct {
		bairroID *int
		cidadeID int
		estadoID int
		paisID   int
		tipo     *string
		nome     string
	}

	var rows []row
	skipped := 0
	for _, r := range records {
		ids, ok := l.resolveCity(r.CityName, r.StateCode)
		if !ok {
			skipped++
			continue
		}

		var bairroID *int
		if r.BairroNome != "" && l.bairroMap != nil {
			bk := bairroKey{strings.ToLower(r.BairroNome), strings.ToLower(r.CityName), strings.ToUpper(r.StateCode)}
			if bid, found := l.bairroMap[bk]; found {
				bairroID = &bid
			}
		}

		var tipo *string
		if r.Tipo != "" {
			tipo = &r.Tipo
		}

		rows = append(rows, row{bairroID, ids.cidadeID, ids.estadoID, ids.paisID, tipo, r.Nome})
	}

	if len(rows) == 0 {
		log.Printf("Logradouros: 0 inseridos, %d sem cidade correspondente", skipped)
		return nil
	}

	count, err := l.db.CopyFrom(ctx,
		pgx.Identifier{"logradouros"},
		[]string{"bairro_id", "cidade_id", "estado_id", "pais_id", "tipo", "nome"},
		pgx.CopyFromSlice(len(rows), func(i int) ([]any, error) {
			r := rows[i]
			return []any{r.bairroID, r.cidadeID, r.estadoID, r.paisID, r.tipo, r.nome}, nil
		}),
	)
	if err != nil {
		return fmt.Errorf("copy logradouros: %w", err)
	}
	log.Printf("Logradouros: %d inseridos, %d sem cidade correspondente", count, skipped)
	return nil
}

// ImportCEPs bulk-inserts CEPs, deduplicating by cep code.
func (l *Loader) ImportCEPs(ctx context.Context, records []CEPRecord) error {
	// Get Brazil pais_id
	var brPaisID int
	if err := l.db.QueryRow(ctx, "SELECT id FROM paises WHERE codigo_iso2 = 'BR'").Scan(&brPaisID); err != nil {
		return fmt.Errorf("get BR pais_id: %w", err)
	}

	type row struct {
		cep            string
		bairroID       *int
		cidadeID       int
		estadoID       int
		paisID         int
		nomeLogradouro *string
		nomeBairro     *string
	}

	seen := make(map[string]bool)
	var rows []row
	skipped := 0

	for _, r := range records {
		if seen[r.CEP] {
			continue
		}
		ids, ok := l.resolveCity(r.CityName, r.StateCode)
		if !ok {
			skipped++
			continue
		}
		seen[r.CEP] = true

		var bairroID *int
		if r.BairroNome != "" && l.bairroMap != nil {
			bk := bairroKey{strings.ToLower(r.BairroNome), strings.ToLower(r.CityName), strings.ToUpper(r.StateCode)}
			if bid, found := l.bairroMap[bk]; found {
				bairroID = &bid
			}
		}

		var nomeLog, nomeBairro *string
		if r.LogradouroNome != "" {
			nomeLog = &r.LogradouroNome
		}
		if r.BairroNome != "" {
			nomeBairro = &r.BairroNome
		}

		rows = append(rows, row{r.CEP, bairroID, ids.cidadeID, ids.estadoID, ids.paisID, nomeLog, nomeBairro})
	}

	if len(rows) == 0 {
		log.Printf("CEPs: 0 inseridos, %d sem cidade correspondente", skipped)
		return nil
	}

	count, err := l.db.CopyFrom(ctx,
		pgx.Identifier{"ceps"},
		[]string{"cep", "bairro_id", "cidade_id", "estado_id", "pais_id", "nome_logradouro", "nome_bairro"},
		pgx.CopyFromSlice(len(rows), func(i int) ([]any, error) {
			r := rows[i]
			return []any{r.cep, r.bairroID, r.cidadeID, r.estadoID, r.paisID, r.nomeLogradouro, r.nomeBairro}, nil
		}),
	)
	if err != nil {
		return fmt.Errorf("copy ceps: %w", err)
	}
	log.Printf("CEPs: %d inseridos, %d sem cidade correspondente", count, skipped)
	return nil
}
