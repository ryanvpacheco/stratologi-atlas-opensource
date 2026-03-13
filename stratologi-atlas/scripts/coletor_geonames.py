# -*- coding: utf-8 -*-
"""
Coletor de dados via GeoNames API
"""

import requests
import json
import time
from datetime import datetime
from config_apis import GEONAMES_USERNAME, GEONAMES_BASE_URL, RATE_LIMITS, MAX_RETRIES, TIMEOUT_SECONDS

class ColetorGeoNames:
    def __init__(self):
        self.username = GEONAMES_USERNAME
        self.base_url = GEONAMES_BASE_URL
        self.delay = RATE_LIMITS["geonames"]["delay_seconds"]
        self.max_retries = MAX_RETRIES
        self.timeout = TIMEOUT_SECONDS
        
    def _fazer_requisicao(self, url, params):
        """Faz requisição com retry automático"""
        for tentativa in range(self.max_retries):
            try:
                time.sleep(self.delay)
                response = requests.get(url, params=params, timeout=self.timeout)
                response.raise_for_status()
                return response.json()
            except Exception as e:
                print(f"      ⚠️  Tentativa {tentativa + 1}/{self.max_retries} falhou: {e}")
                if tentativa == self.max_retries - 1:
                    return None
                time.sleep(self.delay * 2)  # Espera maior antes de retry
        return None
        
    def buscar_divisoes_administrativas(self, country_code):
        """Busca estados/províncias de um país"""
        url = f"{self.base_url}/searchJSON"
        params = {
            'country': country_code,
            'featureCode': 'ADM1',  # Divisões administrativas nível 1
            'maxRows': 1000,
            'username': self.username
        }
        
        resultado = self._fazer_requisicao(url, params)
        if resultado:
            return resultado.get('geonames', [])
        return []
    
    def buscar_cidades(self, country_code, admin_code=None):
        """Busca cidades de um país ou estado"""
        url = f"{self.base_url}/searchJSON"
        params = {
            'country': country_code,
            'featureClass': 'P',  # Populated places (cidades)
            'maxRows': 5000,  # Aumentado para coletar mais cidades
            'username': self.username,
            'orderby': 'population'
        }
        
        if admin_code:
            params['adminCode1'] = admin_code
        
        resultado = self._fazer_requisicao(url, params)
        if resultado:
            return resultado.get('geonames', [])
        return []
    
    def buscar_info_pais(self, country_code):
        """Busca informações gerais do país"""
        url = f"{self.base_url}/countryInfoJSON"
        params = {
            'country': country_code,
            'username': self.username
        }
        
        resultado = self._fazer_requisicao(url, params)
        if resultado and 'geonames' in resultado and len(resultado['geonames']) > 0:
            return resultado['geonames'][0]
        return {}
    
    def processar_pais(self, country_code, country_name_pt, country_name_en):
        """Processa um país completo"""
        print(f"🌍 Processando: {country_name_pt} ({country_code})")
        
        # Buscar informações gerais do país
        info_pais = self.buscar_info_pais(country_code)
        
        # Buscar divisões administrativas
        estados = self.buscar_divisoes_administrativas(country_code)
        print(f"  📍 Estados/Províncias encontrados: {len(estados)}")
        
        # Organizar dados
        dados_pais = {
            "nameEn": country_name_en,
            "iso2": country_code,
            "iso3": info_pais.get('isoAlpha3', ''),
            "capital": info_pais.get('capital', ''),
            "continent": info_pais.get('continentName', ''),
            "currency": info_pais.get('currencyCode', ''),
            "languages": info_pais.get('languages', '').split(','),
            "population": info_pais.get('population', 0),
            "area": info_pais.get('areaInSqKm', 0),
            "states": {},
            "metadata": {
                "totalStates": len(estados),
                "totalCities": 0,
                "source": "GeoNames API",
                "lastUpdated": datetime.now().strftime("%Y-%m-%d"),
                "dataQuality": "complete" if len(estados) > 0 else "minimal"
            }
        }
        
        # Para cada estado, buscar cidades
        if len(estados) > 0:
            for estado in estados:
                estado_nome = estado.get('name', '')
                admin_code = estado.get('adminCode1', '')
                
                cidades = self.buscar_cidades(country_code, admin_code)
                cidades_nomes = [c.get('name', '') for c in cidades]  # TODAS as cidades
                
                if cidades_nomes:
                    dados_pais["states"][estado_nome] = cidades_nomes
                    dados_pais["metadata"]["totalCities"] += len(cidades_nomes)
                    print(f"    • {estado_nome}: {len(cidades_nomes)} cidades")
        else:
            # Se não tem divisões administrativas, buscar cidades direto
            print(f"  ℹ️  Sem divisões administrativas, buscando cidades principais...")
            cidades = self.buscar_cidades(country_code)
            cidades_nomes = [c.get('name', '') for c in cidades]  # TODAS as cidades
            
            if cidades_nomes:
                dados_pais["states"]["Principal"] = cidades_nomes
                dados_pais["metadata"]["totalCities"] = len(cidades_nomes)
                dados_pais["metadata"]["totalStates"] = 1
                print(f"    • Principal: {len(cidades_nomes)} cidades")
        
        return dados_pais

if __name__ == "__main__":
    # Teste rápido
    coletor = ColetorGeoNames()
    
    # Testar com um país pequeno
    print("Testando com Andorra (AD)...")
    dados = coletor.processar_pais('AD', 'Andorra', 'Andorra')
    
    print(f"\n✅ Resultado:")
    print(json.dumps(dados, ensure_ascii=False, indent=2))
