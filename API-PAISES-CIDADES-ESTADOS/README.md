# API de Países, Estados e Cidades

API REST em PHP para consulta de países, estados e cidades do mundo.
Atualmente contém dados completos dos **10 primeiros países** em ordem alfabética.

## 🌍 Países Incluídos (10)

1. Afeganistão
2. África do Sul
3. Albânia
4. Alemanha
5. Andorra
6. Angola
7. Antígua e Barbuda
8. Arábia Saudita
9. Argélia
10. Argentina

## 🚀 Instalação

### 1. Requisitos
- PHP 7.4 ou superior
- MySQL 5.7 ou superior
- Apache com mod_rewrite habilitado

### 2. Configurar Banco de Dados

```bash
# Criar banco e estrutura
mysql -u root -p < database.sql

# Inserir dados completos
mysql -u root -p < dados_completos.sql
```

### 3. Configurar Conexão

Edite o arquivo [config.php](config.php) com suas credenciais:

```php
define('DB_HOST', 'localhost');
define('DB_NAME', 'api_paises');
define('DB_USER', 'root');
define('DB_PASS', 'sua_senha');
```

### 4. Iniciar Servidor

```bash
# Opção 1: Apache
# Coloque os arquivos na pasta htdocs ou www

# Opção 2: Servidor PHP embutido
php -S localhost:8000
```

## 🌐 Internacionalização (i18n)

A API suporta **Português (pt)** e **Inglês (en)** automaticamente!

### Como Funciona

A API detecta o idioma na seguinte ordem de prioridade:

1. **Query Parameter** `?lang=en` ou `?lang=pt` (maior prioridade)
2. **Header HTTP** `Accept-Language: en-US` ou `Accept-Language: pt-BR`
3. **Padrão**: Português (pt) se nenhum for especificado

### Exemplos de Uso

```bash
# Português (padrão)
GET http://localhost:8000/paises

# Inglês via query parameter
GET http://localhost:8000/paises?lang=en

# Inglês via header
curl -H "Accept-Language: en-US" http://localhost:8000/paises
```

### O que é Traduzido

- ✅ Mensagens de sucesso e erro
- ✅ Descrições dos endpoints
- ✅ Nomes dos países (campo `nome` dinâmico)
- ✅ Nomes dos continentes
- ✅ Todas as respostas incluem campo `language` indicando o idioma usado

### Resposta Exemplo

**Português:**
```json
{
  "success": true,
  "language": "pt",
  "message": "API de Países, Estados e Cidades",
  "data": {
    "nome": "Alemanha",
    "continente": "Europa"
  }
}
```

**English:**
```json
{
  "success": true,
  "language": "en",
  "message": "Countries, States and Cities API",
  "data": {
    "nome": "Germany",
    "continente": "Europe"
  }
}
```

## 📡 Endpoints da API

### Países

| Método | Endpoint | Descrição |
|--------|----------|-----------|
| GET | `/paises` | Lista todos os países |
| GET | `/paises/{id}` | Busca país por ID |
| GET | `/paises/{id}/estados` | Lista estados de um país |
| GET | `/paises/{id}/cidades` | Lista todas as cidades de um país |

### Estados

| Método | Endpoint | Descrição |
|--------|----------|-----------|
| GET | `/estados` | Lista todos os estados |
| GET | `/estados/{id}` | Busca estado por ID |
| GET | `/estados/{id}/cidades` | Lista cidades de um estado |

### Cidades

| Método | Endpoint | Descrição |
|--------|----------|-----------|
| GET | `/cidades` | Lista todas as cidades |
| GET | `/cidades/{id}` | Busca cidade por ID |

### Busca

| Método | Endpoint | Descrição |
|--------|----------|-----------|
| GET | `/buscar/pais?nome={nome}` | Busca país por nome |
| GET | `/buscar/cidade?nome={nome}` | Busca cidades por nome |

## 💡 Exemplos de Uso

### Listar todos os países
```bash
GET http://localhost:8000/paises
```

**Resposta:**
```json
{
  "success": true,
  "count": 10,
  "data": [
    {
      "id": 1,
      "nome_pt": "Afeganistão",
      "nome_en": "Afghanistan",
      "codigo_iso2": "AF",
      "codigo_iso3": "AFG",
      "codigo_telefone": "+93",
      "capital": "Cabul",
      "continente": "Ásia",
      "moeda": "Afegane (AFN)",
      "idioma": "Dari, Pashto"
    }
  ]
}
```

### Buscar estados da Alemanha
```bash
GET http://localhost:8000/paises/4/estados
```

### Buscar cidades da Argentina
```bash
GET http://localhost:8000/paises/10/cidades
```

### Buscar país por nome
```bash
GET http://localhost:8000/buscar/pais?nome=Brasil
```

### Buscar cidade por nome
```bash
GET http://localhost:8000/buscar/cidade?nome=Berlin
```

## 📊 Estrutura do Banco de Dados

### Tabela: paises
- `id` - ID único
- `nome_pt` - Nome em português
- `nome_en` - Nome em inglês
- `codigo_iso2` - Código ISO 2 letras
- `codigo_iso3` - Código ISO 3 letras
- `codigo_telefone` - Código de discagem
- `capital` - Capital do país
- `continente` - Continente
- `moeda` - Moeda oficial
- `idioma` - Idiomas oficiais

### Tabela: estados
- `id` - ID único
- `pais_id` - Referência ao país
- `nome` - Nome do estado/província
- `codigo` - Código do estado

### Tabela: cidades
- `id` - ID único
- `estado_id` - Referência ao estado
- `pais_id` - Referência ao país
- `nome` - Nome da cidade
- `populacao` - População estimada
- `latitude` - Coordenada (opcional)
- `longitude` - Coordenada (opcional)

## �� Próximos Passos

Para adicionar os próximos 10 países, você pode:

1. Adicionar os dados no arquivo SQL
2. Executar o script de inserção
3. A API automaticamente disponibilizará os novos dados

## 📝 Notas

- Todos os endpoints retornam JSON com charset UTF-8
- CORS está habilitado para permitir requisições de qualquer origem
- A API usa prepared statements para prevenir SQL injection
- Os dados são fictícios para alguns países menores
