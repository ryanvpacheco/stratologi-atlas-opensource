# Scripts de Coleta de Dados de Países

Este diretório contém scripts para coletar dados completos de todos os 196 países do mundo, incluindo estados/províncias e cidades.

## 📋 Arquivos

- **`config_apis.py`** - Configurações e credenciais das APIs
- **`parser_paises.py`** - Parser do arquivo PAISES-DO-MUNDO
- **`coletor_geonames.py`** - Coletor via GeoNames API
- **`coletor_apis_oficiais.py`** - Coletores de APIs governamentais
- **`atualizar_todos_paises.py`** - Script principal de coleta
- **`validador_dados.py`** - Validador de qualidade dos dados

## 🚀 Configuração Inicial

### 1. Registrar no GeoNames (Gratuito)

1. Acesse: https://www.geonames.org/login
2. Crie uma conta gratuita
3. Copie seu username

### 2. Configurar Credenciais

Edite o arquivo `config_apis.py`:

```python
GEONAMES_USERNAME = "seu_username_aqui"  # Substitua pelo seu username
```

### 3. Instalar Dependências

```bash
pip install requests
```

## 📖 Como Usar

### Coletar Dados de Todos os Países

```bash
cd scripts
python atualizar_todos_paises.py
```

**Características:**
- Processa todos os 196 países em ordem alfabética
- Salva progresso a cada 10 países
- Pode ser interrompido e retomado
- Usa APIs oficiais quando disponível
- Fallback para GeoNames API

### Validar Dados Coletados

```bash
python validador_dados.py
```

**Relatório inclui:**
- Estatísticas gerais
- Cobertura de países
- Qualidade dos dados
- Top 10 países por número de cidades
- Recomendações de melhorias

### Testar Parser de Países

```bash
python parser_paises.py
```

Gera arquivo `paises_lista.json` com todos os países estruturados.

## 🌍 Fontes de Dados

### APIs Oficiais (Prioritárias)

- 🇧🇷 **Brasil**: IBGE API - 5.570 municípios
- 🇦🇷 **Argentina**: API oficial - ~2.300 localidades
- 🇫🇷 **França**: API Gouvernement - ~35.000 communes

### GeoNames API (Padrão)

- Cobertura: 11M+ localizações em 250+ países
- Rate limit: 2.000 requisições/hora (gratuito)
- Delay: 2 segundos entre requisições

## 📊 Estrutura de Dados

O arquivo `dados-localizacao.json` gerado tem a seguinte estrutura:

```json
{
  "version": "2.0.0",
  "lastUpdate": "2025-01-24T17:30:00-03:00",
  "totalCountries": 196,
  "totalStates": 5000,
  "totalCities": 150000,
  "countries": {
    "Brasil": {
      "nameEn": "Brazil",
      "iso2": "BR",
      "iso3": "BRA",
      "capital": "Brasília",
      "continent": "South America",
      "states": {
        "São Paulo": ["São Paulo", "Campinas", ...],
        "Rio de Janeiro": ["Rio de Janeiro", "Niterói", ...]
      },
      "metadata": {
        "totalStates": 27,
        "totalCities": 5570,
        "source": "IBGE API",
        "dataQuality": "complete"
      }
    }
  }
}
```

## ⏱️ Tempo Estimado

- **Primeira execução completa**: 2-3 dias
  - Rate limiting do GeoNames (2 seg/requisição)
  - ~196 países × ~50 requisições = ~16 horas
  
- **Execução incremental**: Minutos
  - Apenas países não processados
  - Progresso salvo automaticamente

## 🔧 Solução de Problemas

### Erro: "Please enter a valid 'username'"

Configure seu username do GeoNames em `config_apis.py`.

### Erro: "Connection timeout"

- Verifique sua conexão com a internet
- Aumente `TIMEOUT_SECONDS` em `config_apis.py`

### Dados incompletos para alguns países

- Normal para países pequenos ou com poucas divisões
- Execute `validador_dados.py` para ver relatório
- Considere usar datasets alternativos

## 📝 Notas

- O script salva progresso automaticamente
- Pode ser interrompido com Ctrl+C e retomado
- Países já processados são pulados automaticamente
- Logs detalhados mostram progresso em tempo real

## 🤝 Contribuindo

Para adicionar suporte a mais APIs oficiais:

1. Edite `config_apis.py` e adicione o endpoint
2. Crie método em `coletor_apis_oficiais.py`
3. Adicione condição em `atualizar_todos_paises.py`

## 📄 Licença

Dados coletados de fontes públicas e APIs oficiais.
