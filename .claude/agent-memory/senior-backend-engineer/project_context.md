---
name: Contexto do projeto Stratologi Atlas
description: Stack, estrutura, decisões arquiteturais e estado atual da API Go de países/estados/cidades
type: project
---

Projeto evoluído de PHP puro para Go (Gin + pgx + PostgreSQL Neon serverless).
Nome do produto: **Stratologi Atlas**.

**Stack confirmada:**
- Linguagem: Go 1.22+
- Framework HTTP: Gin v1.10
- Driver banco: pgx v5 (sem ORM — SQL direto)
- Banco: PostgreSQL 15+ / Neon serverless
- Módulo Go: `github.com/stratologi/atlas`
- Entry point: `cmd/api/main.go`

**Estrutura de pastas:**
```
stratologi-atlas/
  cmd/api/main.go
  internal/config/config.go
  internal/database/database.go
  internal/handlers/{response,health,paises,estados,cidades,buscar}.go
  internal/models/{pais,estado,cidade}.go
  internal/repository/{pais,estado,cidade}_repository.go
  internal/router/router.go
  .env.example
  go.mod
  schema.sql
  Makefile
  README.md
```

**Endpoints implementados (paths em inglês desde 2026-03-13):**
- GET / — info da API
- GET /health — health check com ping ao banco
- GET /countries, GET /countries/:id, GET /countries/:id/states, GET /countries/:id/cities
- GET /states, GET /states/:id, GET /states/:id/cities
- GET /cities, GET /cities/:id
- GET /search/country?name=, GET /search/state?name=, GET /search/city?name=

Swagger tags também renomeadas: Countries, States, Cities, Search (antes Países, Estados, Cidades, Buscar).

**Padrões de resposta:**
- Listas paginadas: `{ success, data, pagination: { page, limit, total, total_pages } }`
- Item único: `{ success, data }`
- Busca: `{ success, count, data }`
- Erro: `{ success: false, error: "mensagem" }`
- Paginação padrão: page=1, limit=20, máximo=100

**Decisões arquiteturais tomadas:**
- `nameField` interpolado em SQL mas com whitelist estrita em `handlers/response.go` — só "nome_pt" ou "nome_en"
- `repository.ErrNotFound` como sentinel para distinguir 404 de 500 nos handlers
- Graceful shutdown com timeout de 10 segundos
- Pool: MaxConnLifetime=30min, MaxConnIdleTime=5min (otimizado para Neon cold-start)
- CORS aberto (API pública, read-only)
- Headers de segurança: X-Content-Type-Options, X-Frame-Options, X-XSS-Protection

**Estado atual (2026-03-13):**
- Todos os arquivos Go criados e completos — sem TODOs
- go.sum ainda não gerado (Go não está instalado no sistema)
- Próximo passo: instalar Go, rodar `go mod tidy`, depois `make migrate` e `make run`

**Why:** Refatoração do PHP para corrigir SQL injection, falta de paginação, sem headers de segurança e arquitetura God Object.
**How to apply:** Qualquer nova feature deve seguir a estrutura handler -> repository, nunca SQL nos handlers.
