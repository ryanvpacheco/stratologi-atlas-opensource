# Stratologi Atlas

> REST API de dados geográficos mundiais — países, estados e cidades.
> Construída em Go com Gin e PostgreSQL serverless (Neon).

> Arquitetura detalhada com diagramas e fluxogramas: [ARCHITECTURE.md](stratologi-atlas/ARCHITECTURE.md)

---

## Visão geral

O Stratologi Atlas é uma API REST que centraliza dados geográficos do mundo inteiro em uma interface simples, rápida e padronizada. O objetivo é cobrir os **195 países reconhecidos pela ONU**, com seus respectivos estados/províncias e cidades.

### Status atual

| Recurso | Cobertura |
|---|---|
| Países | 20 / 195 |
| Estados/Províncias | 27 (apenas Brasil) |
| Cidades | 10 (apenas Brasil) |

O progresso de cada país é rastreado via [GitHub Project](https://github.com/ryanvpacheco/API-PAISES-CIDADES-ESTADOS-RUAS/projects).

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
- PostgreSQL ou conta gratuita no [Neon](https://neon.tech)
- `psql` CLI
- `make` (opcional)

### 1. Clone o repositório

```bash
git clone https://github.com/ryanvpacheco/API-PAISES-CIDADES-ESTADOS-RUAS.git stratologi-atlas
cd stratologi-atlas
```

### 2. Configure as variáveis de ambiente

```bash
cp .env.example .env
```

Edite o `.env`:

```env
DATABASE_URL=postgresql://user:password@host/database?sslmode=require
PORT=8080
GIN_MODE=debug
DB_MAX_CONNECTIONS=10
DB_MIN_CONNECTIONS=2
```

### 3. Instale as dependências

```bash
go mod tidy
```

### 4. Aplique o schema no banco

```bash
make migrate
# ou diretamente:
psql "$DATABASE_URL" -f schema.sql
```

### 5. Inicie o servidor

```bash
make run
# ou:
go run cmd/api/main.go
```

API disponível em `http://localhost:8080`.

---

## Endpoints

### Informações

```
GET /           Informações e versão da API
GET /health     Status da API e conexão com o banco
```

### Países

```
GET /paises                     Lista todos os países
GET /paises/:id                 País por ID
GET /paises/:id/estados         Estados/províncias do país
GET /paises/:id/cidades         Cidades do país
```

### Estados

```
GET /estados                    Lista todos os estados
GET /estados/:id                Estado por ID
GET /estados/:id/cidades        Cidades do estado
```

### Cidades

```
GET /cidades                    Lista todas as cidades
GET /cidades/:id                Cidade por ID
```

### Busca

```
GET /buscar/pais?nome=          Busca país por nome
GET /buscar/estado?nome=        Busca estado por nome
GET /buscar/cidade?nome=        Busca cidade por nome
```

### Parâmetros globais

| Parâmetro | Valores | Padrão | Descrição |
|---|---|---|---|
| `lang` | `pt`, `en` | `pt` | Idioma do nome dos países |
| `page` | inteiro >= 1 | `1` | Página |
| `limit` | 1–100 | `20` | Itens por página |

---

## Formato de resposta

### Lista paginada

```json
{
  "success": true,
  "data": [...],
  "pagination": {
    "page": 1,
    "limit": 20,
    "total": 195,
    "total_pages": 10
  }
}
```

### Item único

```json
{
  "success": true,
  "data": {
    "id": 10,
    "nome": "Brasil",
    "nome_pt": "Brasil",
    "nome_en": "Brazil",
    "codigo_iso2": "BR",
    "codigo_iso3": "BRA",
    "codigo_telefone": "+55",
    "capital": "Brasília",
    "continente": "América",
    "moeda": "Real (BRL)",
    "idioma": "Português"
  }
}
```

### Erro

```json
{
  "success": false,
  "error": "country not found"
}
```

---

## Códigos HTTP

| Código | Situação |
|---|---|
| `200` | Sucesso |
| `400` | Parâmetro inválido |
| `404` | Recurso não encontrado |
| `405` | Método HTTP não permitido |
| `500` | Erro interno |
| `503` | Banco inacessível |

---

## Exemplos

```bash
# Listar países (português)
curl http://localhost:8080/paises

# Listar países (inglês, página 2)
curl "http://localhost:8080/paises?lang=en&page=2&limit=10"

# Buscar país
curl "http://localhost:8080/buscar/pais?nome=bras"

# Estados do Brasil
curl http://localhost:8080/paises/10/estados

# Cidades de São Paulo
curl "http://localhost:8080/estados/1/cidades?page=1&limit=50"

# Health check
curl http://localhost:8080/health
```

---

## Estrutura do projeto

```
stratologi-atlas/
├── cmd/
│   └── api/
│       └── main.go              Ponto de entrada e graceful shutdown
├── internal/
│   ├── config/
│   │   └── config.go            Variáveis de ambiente
│   ├── database/
│   │   └── database.go          Pool de conexão pgx para Neon
│   ├── handlers/
│   │   ├── response.go          Helpers JSON, paginação, parsing
│   │   ├── health.go            GET /health
│   │   ├── paises.go            Handlers de países
│   │   ├── estados.go           Handlers de estados
│   │   ├── cidades.go           Handlers de cidades
│   │   └── buscar.go            Handlers de busca
│   ├── models/
│   │   ├── pais.go
│   │   ├── estado.go
│   │   └── cidade.go
│   ├── repository/
│   │   ├── pais_repository.go
│   │   ├── estado_repository.go
│   │   └── cidade_repository.go
│   └── router/
│       └── router.go            Rotas e middlewares
├── scripts/                     Scripts Python para coleta de dados
├── .env.example
├── go.mod
├── Makefile
└── schema.sql                   DDL PostgreSQL + seed inicial
```

---

## Makefile

```bash
make run       # Roda em modo desenvolvimento
make build     # Compila o binário em ./bin/
make migrate   # Aplica o schema.sql no banco
make tidy      # go mod tidy
make vet       # go vet ./...
make test      # go test ./...
```

---

## Empresa

Desenvolvido por **[Stratologi](https://github.com/ryanvpacheco)** — plataforma de dados e ferramentas para desenvolvedores.
