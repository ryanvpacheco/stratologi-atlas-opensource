# -*- coding: utf-8 -*-
"""
Coletores de APIs governamentais oficiais
"""

import requests
import time
from config_apis import OFFICIAL_APIS

class ColetorAPIsOficiais:
    
    @staticmethod
    def coletar_brasil():
        """Coleta dados do Brasil via IBGE"""
        print("  🇧🇷 Usando API oficial do IBGE...")
        
        try:
            url = f"{OFFICIAL_APIS['BR']}/localidades/municipios"
            response = requests.get(url, timeout=30)
            response.raise_for_status()
            municipios = response.json()
            
            dados = {
                "nameEn": "Brazil",
                "iso2": "BR",
                "iso3": "BRA",
                "capital": "Brasília",
                "continent": "South America",
                "currency": "BRL",
                "languages": ["Portuguese"],
                "states": {},
                "metadata": {
                    "totalStates": 0,
                    "totalCities": len(municipios),
                    "source": "IBGE API",
                    "lastUpdated": time.strftime("%Y-%m-%d"),
                    "dataQuality": "complete"
                }
            }
            
            # Organizar por estado
            for municipio in municipios:
                estado = municipio['microrregiao']['mesorregiao']['UF']['nome']
                cidade = municipio['nome']
                
                if estado not in dados["states"]:
                    dados["states"][estado] = []
                dados["states"][estado].append(cidade)
            
            dados["metadata"]["totalStates"] = len(dados["states"])
            print(f"  ✅ {len(municipios)} municípios em {len(dados['states'])} estados")
            
            return dados
            
        except Exception as e:
            print(f"  ❌ Erro ao coletar dados do Brasil: {e}")
            return None
    
    @staticmethod
    def coletar_argentina():
        """Coleta dados da Argentina"""
        print("  🇦🇷 Usando API oficial da Argentina...")
        
        try:
            url = f"{OFFICIAL_APIS['AR']}/localidades?max=5000"
            response = requests.get(url, timeout=30)
            response.raise_for_status()
            resultado = response.json()
            localidades = resultado.get('localidades', [])
            
            dados = {
                "nameEn": "Argentina",
                "iso2": "AR",
                "iso3": "ARG",
                "capital": "Buenos Aires",
                "continent": "South America",
                "currency": "ARS",
                "languages": ["Spanish"],
                "states": {},
                "metadata": {
                    "totalStates": 0,
                    "totalCities": len(localidades),
                    "source": "Argentina Official API",
                    "lastUpdated": time.strftime("%Y-%m-%d"),
                    "dataQuality": "complete"
                }
            }
            
            # Organizar por província
            for localidade in localidades:
                provincia = localidade.get('provincia', {}).get('nombre', '')
                cidade = localidade.get('nombre', '')
                
                if provincia and cidade:
                    if provincia not in dados["states"]:
                        dados["states"][provincia] = []
                    dados["states"][provincia].append(cidade)
            
            dados["metadata"]["totalStates"] = len(dados["states"])
            print(f"  ✅ {len(localidades)} localidades em {len(dados['states'])} províncias")
            
            return dados
            
        except Exception as e:
            print(f"  ❌ Erro ao coletar dados da Argentina: {e}")
            return None
    
    @staticmethod
    def coletar_franca():
        """Coleta dados da França"""
        print("  🇫🇷 Usando API oficial da França...")
        
        try:
            url = f"{OFFICIAL_APIS['FR']}/communes"
            response = requests.get(url, timeout=30)
            response.raise_for_status()
            communes = response.json()
            
            dados = {
                "nameEn": "France",
                "iso2": "FR",
                "iso3": "FRA",
                "capital": "Paris",
                "continent": "Europe",
                "currency": "EUR",
                "languages": ["French"],
                "states": {},
                "metadata": {
                    "totalStates": 0,
                    "totalCities": len(communes),
                    "source": "France Official API",
                    "lastUpdated": time.strftime("%Y-%m-%d"),
                    "dataQuality": "complete"
                }
            }
            
            # Organizar por departamento
            for commune in communes:
                departamento = commune.get('codeDepartement', 'Desconhecido')
                cidade = commune.get('nom', '')
                
                if cidade:
                    if departamento not in dados["states"]:
                        dados["states"][departamento] = []
                    dados["states"][departamento].append(cidade)
            
            dados["metadata"]["totalStates"] = len(dados["states"])
            print(f"  ✅ {len(communes)} communes em {len(dados['states'])} departamentos")
            
            return dados
            
        except Exception as e:
            print(f"  ❌ Erro ao coletar dados da França: {e}")
            return None

if __name__ == "__main__":
    # Testar coletores
    print("Testando coletor do Brasil...")
    dados_br = ColetorAPIsOficiais.coletar_brasil()
    if dados_br:
        print(f"\n✅ Brasil: {dados_br['metadata']['totalCities']} cidades")
