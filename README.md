# Stratologi Atlas

> REST API de dados geográficos mundiais — países, estados e cidades.
> Construída em Go com Gin e PostgreSQL serverless (Neon).

---

## Sumário

1. [Visão Geral](#visão-geral)
2. [Arquitetura](#arquitetura)
3. [Fluxo de uma Request](#fluxo-de-uma-request)
4. [Estrutura de Camadas](#estrutura-de-camadas)
5. [Modelo de Dados](#modelo-de-dados)
6. [Pipeline de Dados](#pipeline-de-dados-geográficos)
7. [Roadmap](#roadmap)
8. [Stack](#stack)
9. [Como rodar localmente](#como-rodar-localmente)
10. [Endpoints](#endpoints)
11. [Exemplos](#exemplos)

---

## Visão Geral

O Stratologi Atlas é uma API REST que centraliza dados geográficos do mundo inteiro em uma interface simples, rápida e padronizada. O objetivo é cobrir os **195 países reconhecidos pela ONU**, com seus respectivos estados/províncias e cidades.

### Status atual

| Recurso | Cobertura |
|---|---|
| Países | 20 / 195 |
| Estados/Províncias | 27 (apenas Brasil) |
| Cidades | 10 (apenas Brasil) |

O progresso de cada país é rastreado via [GitHub Project](https://github.com/users/ryanvpacheco/projects/13).

---

## Arquitetura

Visão macro do sistema — do cliente HTTP até o banco de dados.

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

> Na Fase 1 (atual) o cliente acessa a Go API diretamente. O API Gateway é planejado para a Fase 3.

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

## Fluxo de uma Request

Ciclo completo de `GET /paises?page=2&limit=10&lang=en`.

```mermaid
flowchart TD
  A([Cliente envia GET /paises]) --> B[Gin Router roteia\npara PaisHandler.List]
  B --> C{parsePagination\nparseLang válidos?}

  C -- "param inválido" --> E400([400 Bad Request\n{success:false, error:...}])

  C -- ok --> D[Handler chama\nPaisRepository.ListAll\noffset · limit · ctx]

  D --> F[(pgxpool.Query\nSELECT ... LIMIT $1 OFFSET $2\nSELECT COUNT FROM paises)]

  F -- "pgx.ErrNoRows" --> G404([404 Not Found\n{success:false, error:...}])
  F -- "erro de conexão" --> G500([500 Internal Server Error\n{success:false, error:...}])

  F -- rows OK --> H[scanPaises\npreenche models.Pais]

  H --> I[buildPagination\npage · limit · total · total_pages]

  I --> J([200 OK\n{success:true, data, pagination}])

  style E400 fill:#e63946,color:#fff,stroke:#c1121f
  style G404 fill:#e63946,color:#fff,stroke:#c1121f
  style G500 fill:#e63946,color:#fff,stroke:#c1121f
  style J    fill:#2d6a4f,color:#fff,stroke:#1b4332
  style A    fill:#e9ecef,stroke:#adb5bd,color:#000
```

### Tratamento de erros por camada

| Camada | Tipo de erro | HTTP retornado |
|--------|-------------|----------------|
| Handler | `page` ou `limit` inválido | `400 Bad Request` |
| Handler | `:id` não numérico | `400 Bad Request` |
| Repository | `pgx.ErrNoRows` → `ErrNotFound` | `404 Not Found` |
| Repository | qualquer outro erro pgx | `500 Internal Server Error` |
| Router | rota não encontrada | `404` JSON |
| Router | método não permitido | `405` JSON |
| Middleware | panic | `500` via `gin.Recovery()` |

---

## Estrutura de Camadas

```mermaid
graph TD
  subgraph "Ponto de entrada"
    MAIN["cmd/api/main.go\n────────────────\ncarrega .env · instancia config · pool · repos · handlers\ninicia http.Server · graceful shutdown 10s"]
  end

  subgraph "internal/config"
    CFG["config.go\nlê DATABASE_URL · PORT · GIN_MODE · MAX_DB_CONNS"]
  end

  subgraph "internal/database"
    DB["database.go\npgxpool · MaxConns · MinConns\nMaxConnLifetime 30min · MaxConnIdleTime 5min"]
  end

  subgraph "internal/router"
    RT["router.go\ngin.New + middlewares\nCORS · SecurityHeaders · Recovery\nregistra rotas · NoRoute / NoMethod JSON"]
  end

  subgraph "internal/handlers"
    RP["response.go — helpers\nparsePagination · parseID · parseLang · nameField"]
    HP["paises.go"]
    HE["estados.go"]
    HC["cidades.go"]
    HB["buscar.go"]
    HH["health.go"]
  end

  subgraph "internal/repository"
    RPR["pais_repository.go\nListAll · GetByID · SearchByName"]
    RER["estado_repository.go\nListAll · GetByID · ListByPais · SearchByName"]
    RCR["cidade_repository.go\nListAll · GetByID · ListByPais · ListByEstado · SearchByName"]
  end

  subgraph "internal/models"
    MP["pais.go"]
    ME["estado.go"]
    MC["cidade.go"]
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

**Regras de dependência:**
- Handlers nunca escrevem SQL — toda query vive nos repositories
- Repositories nunca importam `net/http` ou `gin`
- Models são structs puras sem lógica de negócio
- `repository.ErrNotFound` é o único sentinel — handlers convertem em `404`, qualquer outro erro vira `500`

---

## Modelo de Dados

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
    decimal     latitude
    decimal     longitude
    timestamptz created_at
    timestamptz updated_at
  }

  paises   ||--o{ estados  : "tem"
  paises   ||--o{ cidades  : "tem"
  estados  ||--o{ cidades  : "tem"
```

---

## Pipeline de Dados Geográficos

```mermaid
flowchart LR
  subgraph "Planejamento"
    GH["Issue no GitHub\n(1 por país)"]
  end

  subgraph "Coleta"
    GN["GeoNames API\ngeonames.org"]
    SC["Scripts Python\nscripts/coletor_geonames.py\nscripts/parser_paises.py\nscripts/validador_dados.py"]
  end

  subgraph "Carga"
    SQL["INSERT .sql gerado\nON CONFLICT DO NOTHING"]
  end

  subgraph "Banco"
    NEON[("Neon\nPostgreSQL")]
  end

  GH --> SC
  SC --> GN
  GN --> SC
  SC --> SQL
  SQL --> NEON

  style GH   fill:#e9ecef,stroke:#adb5bd,color:#000
  style GN   fill:#f5a623,stroke:#c47d0e,color:#000
  style NEON fill:#2d6a4f,stroke:#1b4332,color:#fff
```

---

## Roadmap

```mermaid
timeline
  title Stratologi Atlas — Roadmap

  section Fase 1 — Fundação (atual)
    Estrutura Go completa     : cmd/api/main.go
                              : internal/config · database · router
                              : handlers · repository · models
    Endpoints implementados   : GET /paises · /estados · /cidades
                              : GET /buscar · GET /health
    Dados iniciais            : 20 países · 27 estados BR · 10 cidades SP
    Qualidade                 : Paginação · Bilinguismo pt/en
                              : Graceful shutdown · Headers de segurança

  section Fase 2 — Dados Completos
    195 países populados      : scripts Python + GeoNames API
    Estados e cidades globais : foco inicial em América Latina
    Infraestrutura            : Docker Compose · CI/CD GitHub Actions

  section Fase 3 — Produção e Monetização
    Deploy cloud              : Railway ou Render
    API Gateway               : Kong ou Unkey
                              : API Key · rate limiting · billing
    Observabilidade           : logs JSON · métricas Prometheus
    Documentação pública      : OpenAPI 3.0 / Swagger UI
```

---

## Stack

| Componente | Tecnologia |
|---|---|
| Linguagem | Go 1.22+ |
| Framework HTTP | Gin v1.10 |
| Driver de banco | pgx v5 (sem ORM) |
| Banco de dados | PostgreSQL 17 / Neon serverless |
| Variáveis de ambiente | godotenv |

---

## Como rodar localmente

### Pré-requisitos

- [Go 1.22+](https://go.dev/dl/)
- Conta gratuita no [Neon](https://neon.tech) ou PostgreSQL local
- `psql` CLI
- `make` (opcional)

### 1. Clone o repositório

```bash
git clone https://github.com/ryanvpacheco/stratologi-atlas.git
cd stratologi-atlas/stratologi-atlas
```

### 2. Configure as variáveis de ambiente

```bash
cp .env.example .env
# edite .env com sua DATABASE_URL
```

### 3. Instale as dependências

```bash
go mod tidy
```

### 4. Aplique o schema no banco

```bash
make migrate
```

### 5. Inicie o servidor

```bash
make run
```

API disponível em `http://localhost:8080`.

---

## Endpoints

```
GET /                           Informações da API
GET /health                     Status e conexão com banco

GET /paises                     Lista países
GET /paises/:id                 País por ID
GET /paises/:id/estados         Estados do país
GET /paises/:id/cidades         Cidades do país

GET /estados                    Lista estados
GET /estados/:id                Estado por ID
GET /estados/:id/cidades        Cidades do estado

GET /cidades                    Lista cidades
GET /cidades/:id                Cidade por ID

GET /buscar/pais?nome=          Busca país por nome
GET /buscar/estado?nome=        Busca estado por nome
GET /buscar/cidade?nome=        Busca cidade por nome
```

### Parâmetros globais

| Parâmetro | Valores | Padrão | Descrição |
|---|---|---|---|
| `lang` | `pt`, `en` | `pt` | Idioma dos nomes |
| `page` | inteiro >= 1 | `1` | Página |
| `limit` | 1–100 | `20` | Itens por página |

---

## Formato de resposta

```json
// Lista paginada
{
  "success": true,
  "data": [...],
  "pagination": { "page": 1, "limit": 20, "total": 195, "total_pages": 10 }
}

// Item único
{
  "success": true,
  "data": { "id": 10, "nome": "Brasil", "codigo_iso2": "BR", ... }
}

// Erro
{
  "success": false,
  "error": "country not found"
}
```

---

## Exemplos

```bash
curl http://localhost:8080/paises
curl "http://localhost:8080/paises?lang=en&page=2&limit=10"
curl "http://localhost:8080/buscar/pais?nome=bras"
curl http://localhost:8080/paises/10/estados
curl "http://localhost:8080/estados/1/cidades?page=1&limit=50"
curl http://localhost:8080/health
```

---

## Makefile

```bash
make run       # Desenvolvimento
make build     # Compila em ./bin/
make migrate   # Aplica schema.sql
make tidy      # go mod tidy
make vet       # go vet ./...
make test      # go test ./...
```

---

Desenvolvido por **[Stratologi](https://github.com/ryanvpacheco)** — plataforma de dados e ferramentas para desenvolvedores.
