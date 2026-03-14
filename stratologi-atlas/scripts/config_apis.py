# -*- coding: utf-8 -*-
"""
Configurações de APIs para coleta de dados de países
"""

# ==================== CREDENCIAIS ====================
# Registre-se gratuitamente em: https://www.geonames.org/login
GEONAMES_USERNAME = "your_geonames_username"  # Username configurado

# ==================== ENDPOINTS ====================
GEONAMES_BASE_URL = "http://api.geonames.org"

# APIs oficiais por país (ISO2 code)
OFFICIAL_APIS = {
    "BR": "https://servicodados.ibge.gov.br/api/v1",
    "AR": "https://apis.datos.gob.ar/georef/api",
    "CL": "https://apis.digital.gob.cl/dpa",
    "CO": "https://www.datos.gov.co/resource",
    "MX": "https://gaia.inegi.org.mx/wscatgeo",
    "US": "https://api.census.gov/data",
    "FR": "https://geo.api.gouv.fr",
    "DE": "https://www.destatis.de/api",
    "UK": "https://geoportal.statistics.gov.uk/api",
    "JP": "https://www.e-stat.go.jp/api",
    "IN": "https://data.gov.in/api"
}

# ==================== RATE LIMITING ====================
RATE_LIMITS = {
    "geonames": {
        "requests_per_hour": 2000,
        "delay_seconds": 2  # Delay entre requisições
    },
    "default": {
        "requests_per_hour": 1000,
        "delay_seconds": 1
    }
}

# ==================== CONFIGURAÇÕES GERAIS ====================
MAX_RETRIES = 3  # Número de tentativas em caso de erro
TIMEOUT_SECONDS = 30  # Timeout para requisições HTTP
SAVE_PROGRESS_EVERY = 10  # Salvar progresso a cada N países
