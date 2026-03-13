# Arquitetura — Stratologi Atlas

> REST API de dados geográficos mundiais (países, estados, cidades).
> Stack: Go 1.23 · Gin v1.10 · pgx v5 · PostgreSQL 15 (Neon serverless)
> Módulo: `github.com/stratologi/atlas`

---

## Sumário

1. [Visão Geral da Arquitetura](#1-visão-geral-da-arquitetura)
2. [Fluxo de uma Request](#2-fluxo-de-uma-request)
3. [Estrutura de Camadas](#3-estrutura-de-camadas)
4. [Modelo de Dados](#4-modelo-de-dados)
5. [Pipeline de Dados Geográficos](#5-pipeline-de-dados-geográficos)
6. [Roadmap de Produto](#6-roadmap-de-produto)

---

## 1. Visão Geral da Arquitetura

O diagrama abaixo representa a visão macro do sistema — do cliente HTTP até o banco de dados — incluindo a camada de API Gateway planejada para a Fase 3.

```mermaid
block-beta
  columns 3

  Client(["Cliente HTTP\n(browser / app / curl)"])
  space
  space

  space
  Gateway["API Gateway\n(Kong / Unkey)\n\nauthn · rate limit\nbilling · analytics\n[Fase 3]"]
  space

  space
  API["Go API\n(Stratologi Atlas)\n\nGin · pgx · godotenv\nPort: 8080"]
  space

  space
  DB[("PostgreSQL\nNeon serverless\n\npaises · estados\ncidades")]
  space

  Client-- "HTTPS" -->Gateway
  Gateway-- "HTTP interno" -->API
  API-- "pgx pool\n(TLS)" -->DB

  style Gateway fill:#f5a623,stroke:#c47d0e,color:#000
  style API    fill:#0077b6,stroke:#005f8e,color:#fff
  style DB     fill:#2d6a4f,stroke:#1b4332,color:#fff
  style Client fill:#e9ecef,stroke:#adb5bd,color:#000
```

> **Nota sobre o Gateway:** na Fase 1 (atual) o cliente acessa a Go API diretamente. O API Gateway é um componente planejado para a Fase 3 e aparece aqui para orientar decisões de design (ex.: não implementar auth dentro da API, pois ela será read-only e pública).

### Internos da Go API

```mermaid
flowchart LR
  subgraph "Go API — internal/"
    direction LR
    RQ["HTTP Request"]
    MW["Middlewares\n────────────\nCORS\nSecurity Headers\nRecovery · Logger"]
    RT["Router\nrouter/router.go\n────────────\nGin Engine\nrotas registradas\n404 / 405 handlers"]
    HA["Handlers\nhandlers/*.go\n────────────\nparseID\nparsePagination\nparseLang\nrespondError"]
    RE["Repositories\nrepository/*.go\n────────────\nSQL direto via pgx\nErrNotFound sentinel"]
    PO["DB Pool\ndatabase/database.go\n────────────\npgxpool\nMaxConns / MinConns\nLifetime / IdleTime"]
    DB[("Neon\nPostgreSQL")]

    RQ --> MW --> RT --> HA --> RE --> PO --> DB
  end
```

---

## 2. Fluxo de uma Request

Ciclo completo de uma requisição de listagem paginada (ex.: `GET /paises?page=2&limit=10&lang=en`).

```mermaid
flowchart TD
  A([Cliente envia GET /paises]) --> B[Gin Router roteia\npara PaisHandler.List]
  B --> C{parsePagination\nparseLang válidos?}

  C -- "param inválido" --> E400([400 Bad Request\n{success:false, error:...}])

  C -- ok --> D[Handler chama\nPaisRepository.ListAll\noffset · limit · ctx]

  D --> F[(pgxpool.Query\nSELECT ... LIMIT $1 OFFSET $2\nSELECT COUNT* FROM paises)]

  F -- "pgx.ErrNoRows\nou rows vazio" --> G404([404 Not Found\n{success:false, error:...}])
  F -- "erro de conexão\nou query" --> G500([500 Internal Server Error\n{success:false, error:...}])

  F -- rows OK --> H[scanPaises\npreenche []models.Pais]

  H --> I[buildPagination\npage · limit · total\ntotal_pages]

  I --> J([200 OK — JSON paginado\n{success:true, data:[...],\npagination:{page,limit,total,total_pages}}])

  style E400 fill:#e63946,color:#fff,stroke:#c1121f
  style G404 fill:#e63946,color:#fff,stroke:#c1121f
  style G500 fill:#e63946,color:#fff,stroke:#c1121f
  style J    fill:#2d6a4f,color:#fff,stroke:#1b4332
  style A    fill:#e9ecef,stroke:#adb5bd,color:#000
```

### Tratamento de erros por camada

| Camada | Tipo de erro | HTTP retornado |
|--------|-------------|----------------|
| Handler | `page` ou `limit` não numérico / `< 1` | `400 Bad Request` |
| Handler | `:id` não numérico / `< 1` | `400 Bad Request` |
| Repository | `pgx.ErrNoRows` → `repository.ErrNotFound` | `404 Not Found` |
| Repository | qualquer outro erro pgx | `500 Internal Server Error` |
| Router | rota não encontrada | `404` (JSON customizado) |
| Router | método não permitido | `405` (JSON customizado) |
| Middleware | panic em handler | `500` via `gin.Recovery()` |

---

## 3. Estrutura de Camadas

```mermaid
graph TD
  subgraph "Ponto de entrada"
    MAIN["cmd/api/main.go\n────────────────\ncarrega .env via godotenv\ninstancia config · pool · repos · handlers\ninicia http.Server\ngraceful shutdown 10s"]
  end

  subgraph "internal/config"
    CFG["config.go\n────────────────\nlê variáveis de ambiente\nDATABASE_URL · PORT\nGIN_MODE · MAX_DB_CONNS"]
  end

  subgraph "internal/database"
    DB["database.go\n────────────────\npgxpool.NewWithConfig\nMaxConns · MinConns\nMaxConnLifetime 30min\nMaxConnIdleTime 5min\nPing timeout 5s"]
  end

  subgraph "internal/router"
    RT["router.go\n────────────────\ngin.New + middlewares\nsecurityHeaders()\ncorsHeaders()\nregistra todas as rotas\nNoRoute / NoMethod JSON"]
  end

  subgraph "internal/handlers"
    RP["response.go — helpers\nparsePagination · parseID\nparseLang · nameField\nsuccessList · successItem\nsuccessSearch · respondError"]
    HP["paises.go"]
    HE["estados.go"]
    HC["cidades.go"]
    HB["buscar.go"]
    HH["health.go — ping DB"]
  end

  subgraph "internal/repository"
    RPR["pais_repository.go\nListAll · GetByID\nSearchByName"]
    RER["estado_repository.go\nListAll · GetByID\nListByPais · SearchByName"]
    RCR["cidade_repository.go\nListAll · GetByID\nListByPais · ListByEstado\nSearchByName"]
  end

  subgraph "internal/models"
    MP["pais.go — struct Pais"]
    ME["estado.go — struct Estado"]
    MC["cidade.go — struct Cidade"]
  end

  MAIN --> CFG
  MAIN --> DB
  MAIN --> RT
  RT --> HP & HE & HC & HB & HH
  HP --> RPR
  HE --> RER
  HC --> RCR
  HB --> RPR & RER & RCR
  RPR & RER & RCR --> MP & ME & MC
```

### Regras de dependência

- **Handlers nunca escrevem SQL.** Toda consulta ao banco vive nos repositories.
- **Repositories nunca conhecem HTTP.** Nunca importam `net/http` ou `gin`.
- **Models são structs puras.** Sem métodos de negócio, sem tags de validação — apenas mapeamento de colunas.
- **`nameField`** é a única interpolação de string em SQL; protegida por whitelist estrita (`"nome_pt"` | `"nome_en"`).
- **`repository.ErrNotFound`** é o único sentinel de domínio; handlers o convertem em `404`, qualquer outro erro vira `500`.

---

## 4. Modelo de Dados

```mermaid
erDiagram
  paises {
    serial      id              PK
    varchar100  nome_pt
    varchar100  nome_en
    char2       codigo_iso2
    char3       codigo_iso3
    varchar10   codigo_telefone
    varchar100  capital
    varchar50   continente
    varchar50   moeda
    varchar100  idioma
    timestamptz created_at
    timestamptz updated_at
  }

  estados {
    serial      id         PK
    int         pais_id    FK
    varchar100  nome
    varchar10   codigo
    timestamptz created_at
    timestamptz updated_at
  }

  cidades {
    serial      id         PK
    int         estado_id  FK
    int         pais_id    FK
    varchar100  nome
    int         populacao
    decimal108  latitude
    decimal118  longitude
    timestamptz created_at
    timestamptz updated_at
  }

  paises   ||--o{ estados  : "tem"
  paises   ||--o{ cidades  : "tem"
  estados  ||--o{ cidades  : "tem"
```

### Índices criados no schema.sql

| Tabela | Coluna(s) | Motivo |
|--------|-----------|--------|
| `paises` | `nome_pt` | ordenação padrão das listagens |
| `paises` | `nome_en` | busca ILIKE em inglês |
| `paises` | `codigo_iso2` | lookup por código ISO |
| `paises` | `continente` | filtro futuro por continente |
| `estados` | `pais_id` | JOIN em `/paises/:id/estados` |
| `estados` | `nome` | busca ILIKE |
| `cidades` | `estado_id` | JOIN em `/estados/:id/cidades` |
| `cidades` | `pais_id` | JOIN em `/paises/:id/cidades` |
| `cidades` | `nome` | busca ILIKE |

### Trigger `set_updated_at`

Aplicado às três tabelas via `BEFORE UPDATE`. Garante que `updated_at` reflita sempre a última modificação sem exigir lógica na aplicação.

---

## 5. Pipeline de Dados Geográficos

Como os dados chegam ao banco — do planejamento à inserção.

```mermaid
flowchart LR
  subgraph "Planejamento"
    GH["Issue no GitHub\n(ex: 'popular estados EUA')"]
  end

  subgraph "Coleta"
    GN["GeoNames API\n(geonames.org)\nHTTP GET geonames.org/..."]
    SC["Scripts Python\nscripts/\ncoletor_geonames.py\nparser_paises.py\nvalidador_dados.py"]
  end

  subgraph "Carga"
    SQL["Arquivo .sql gerado\nINSERT INTO estados ...\nON CONFLICT DO NOTHING"]
    SEED["schema.sql\nINSERT seed inicial\n20 países · 27 estados BR\n10 cidades SP"]
  end

  subgraph "Banco"
    NEON[("Neon\nPostgreSQL\n(serverless)")]
  end

  GH --> SC
  SC --> GN
  GN --> SC
  SC --> SQL
  SQL --> NEON
  SEED --> NEON

  style GH   fill:#e9ecef,stroke:#adb5bd,color:#000
  style GN   fill:#f5a623,stroke:#c47d0e,color:#000
  style NEON fill:#2d6a4f,stroke:#1b4332,color:#fff
```

**Dados iniciais (schema.sql seed):**

- 20 países com todos os campos (ISO2, ISO3, capital, continente, moeda, idioma)
- 27 estados do Brasil com código UF
- 10 cidades do estado de São Paulo com dados de população

**Política de idempotência:** todos os `INSERT` usam `ON CONFLICT DO NOTHING`, permitindo re-execução do `schema.sql` sem duplicação de dados.

---

## 6. Roadmap de Produto

```mermaid
timeline
  title Stratologi Atlas — Roadmap

  section Fase 1 — Fundação (atual)
    Estrutura Go completa     : cmd/api/main.go
                              : internal/config · database · router
                              : handlers · repository · models
    Endpoints implementados   : GET /paises · /estados · /cidades
                              : GET /buscar/pais · /estado · /cidade
                              : GET /health · GET /
    Dados iniciais            : 20 países seed
                              : 27 estados BR
                              : 10 cidades SP
    Qualidade                 : Paginação page/limit/total_pages
                              : Bilinguismo pt/en via ?lang
                              : Graceful shutdown 10s
                              : Headers de segurança + CORS

  section Fase 2 — Dados Completos
    195 países populados      : scripts Python + GeoNames API
                              : todos os continentes
    Estados e cidades globais : foco inicial em América Latina
                              : depois Europa e Ásia
    Dados enriquecidos        : latitude/longitude nas cidades
                              : populacao preenchida
    Infraestrutura            : Docker Compose local
                              : Makefile com migrate/seed/run
                              : CI/CD GitHub Actions

  section Fase 3 — Produção e Monetização
    Deploy cloud              : Railway ou Render
                              : variáveis de ambiente gerenciadas
    API Gateway               : Kong ou Unkey
                              : autenticação via API Key
                              : rate limiting por plano
                              : billing e analytics
    Observabilidade           : logs estruturados JSON
                              : métricas Prometheus
                              : health check avançado
    Documentação pública      : OpenAPI 3.0 / Swagger UI
                              : página de produto
```

### Estado atual detalhado (Fase 1)

| Componente | Status |
|-----------|--------|
| Estrutura de pacotes Go | Completo |
| Todos os handlers | Completo |
| Todos os repositories | Completo |
| Models + schema.sql | Completo |
| Makefile + .env.example | Completo |
| go.sum gerado | Pendente (requer `go mod tidy`) |
| Dados populados no Neon | Pendente (requer `make migrate`) |
| Testes automatizados | Planejado para Fase 2 |
| Swagger / OpenAPI | Planejado para Fase 3 |

---

## Decisões Arquiteturais Registradas

| Decisão | Escolha | Alternativa descartada | Motivo |
|---------|---------|------------------------|--------|
| ORM vs SQL direto | SQL direto via pgx | GORM / sqlc | Controle total sobre queries; sem magic; performance previsível |
| Auth na API | Sem auth (read-only pública) | JWT embutido | Auth será responsabilidade do API Gateway na Fase 3 |
| Pool de conexões | MaxConnLifetime=30min / IdleTime=5min | valores padrão | Reduz cold-start do Neon que encerra conexões idle em ~5min |
| Interpolação de campo nome | Whitelist `nome_pt` / `nome_en` | query dinâmica livre | Evita SQL injection enquanto suporta bilinguismo |
| Sentinel de erro | `repository.ErrNotFound` | retorno de bool | Permite distinguir 404 de 500 sem acoplar HTTP ao repository |
| CORS | Aberto (`*`) | restrito por origem | API pública, read-only; não há estado ou autenticação para proteger |
| Graceful shutdown | 10 segundos | shutdown imediato | Permite que requests em voo completem; alinhado com Railway/Render |
