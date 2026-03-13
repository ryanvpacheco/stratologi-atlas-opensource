# -*- coding: utf-8 -*-
"""
Script para coletar dados apenas de países com APIs oficiais
Não depende do GeoNames
"""

import json
import os
from datetime import datetime
from parser_paises import parse_paises_do_mundo
from coletor_apis_oficiais import ColetorAPIsOficiais

def coletar_apis_oficiais(arquivo_paises='../PAISES-DO-MUNDO', arquivo_saida='../dados-localizacao.json'):
    """
    Coleta dados apenas de países com APIs oficiais
    """
    
    print("=" * 70)
    print("🌍 COLETOR DE DADOS - APIS OFICIAIS")
    print("=" * 70)
    
    # Parsear lista de países
    print("\n📋 Carregando lista de países...")
    paises = parse_paises_do_mundo(arquivo_paises)
    print(f"✅ {len(paises)} países carregados")
    
    # Inicializar coletor
    coletor_oficial = ColetorAPIsOficiais()
    
    # Estrutura base
    dados_completos = {
        "version": "2.0.0",
        "lastUpdate": datetime.now().isoformat(),
        "totalCountries": 0,
        "totalStates": 0,
        "totalCities": 0,
        "sources": {
            "primary": "Official Government APIs",
            "note": "GeoNames data will be added later"
        },
        "countries": {}
    }
    
    # Carregar progresso anterior se existir
    if os.path.exists(arquivo_saida):
        print(f"\n📂 Arquivo existente encontrado, carregando progresso...")
        try:
            with open(arquivo_saida, 'r', encoding='utf-8') as f:
                dados_anteriores = json.load(f)
                dados_completos["countries"] = dados_anteriores.get("countries", {})
                print(f"✅ {len(dados_completos['countries'])} países já processados")
        except Exception as e:
            print(f"⚠️  Erro ao carregar progresso anterior: {e}")
    
    # Países com APIs oficiais
    paises_oficiais = {
        'BR': 'Brasil',
        'AR': 'Argentina',
        'FR': 'França'
    }
    
    print(f"\n{'=' * 70}")
    print("🚀 COLETANDO DADOS DE PAÍSES COM APIS OFICIAIS")
    print(f"{'=' * 70}\n")
    
    paises_processados = 0
    
    for pais in paises:
        if pais['iso2'] not in paises_oficiais:
            continue
            
        # Pular se já foi processado
        if pais['nome_pt'] in dados_completos["countries"]:
            print(f"⏭️  {pais['nome_pt']} - Já processado, pulando...")
            continue
        
        print(f"\n{'=' * 70}")
        print(f"{pais['nome_pt']} ({pais['iso2']})")
        print(f"{'=' * 70}")
        
        try:
            dados_pais = None
            
            # Coletar via API oficial
            if pais['iso2'] == 'BR':
                print("📡 Usando API do IBGE...")
                dados_pais = coletor_oficial.coletar_brasil()
            elif pais['iso2'] == 'AR':
                print("📡 Usando API oficial da Argentina...")
                dados_pais = coletor_oficial.coletar_argentina()
            elif pais['iso2'] == 'FR':
                print("📡 Usando API do governo francês...")
                dados_pais = coletor_oficial.coletar_franca()
            
            # Adicionar aos dados completos
            if dados_pais:
                dados_completos["countries"][pais['nome_pt']] = dados_pais
                dados_completos["totalStates"] += dados_pais["metadata"]["totalStates"]
                dados_completos["totalCities"] += dados_pais["metadata"]["totalCities"]
                dados_completos["totalCountries"] += 1
                paises_processados += 1
                
                print(f"✅ Concluído: {dados_pais['metadata']['totalCities']} cidades em {dados_pais['metadata']['totalStates']} divisões")
            else:
                print(f"⚠️  Nenhum dado coletado para {pais['nome_pt']}")
        
        except Exception as e:
            print(f"❌ Erro ao processar {pais['nome_pt']}: {e}")
            continue
    
    # Atualizar totais finais
    dados_completos["lastUpdate"] = datetime.now().isoformat()
    
    # Salvar dados
    try:
        with open(arquivo_saida, 'w', encoding='utf-8') as f:
            json.dump(dados_completos, f, ensure_ascii=False, indent=2)
        print(f"\n✅ Dados salvos em: {arquivo_saida}")
    except Exception as e:
        print(f"❌ Erro ao salvar dados: {e}")
    
    # Relatório final
    print(f"\n{'=' * 70}")
    print("🎉 COLETA CONCLUÍDA!")
    print(f"{'=' * 70}")
    print(f"\n📊 Estatísticas:")
    print(f"  • Países processados: {dados_completos['totalCountries']}")
    print(f"  • Total de estados/províncias: {dados_completos['totalStates']}")
    print(f"  • Total de cidades: {dados_completos['totalCities']}")
    print(f"\n💡 Próximo passo: Aguardar ativação do GeoNames para coletar os demais países")
    print(f"{'=' * 70}\n")

if __name__ == "__main__":
    coletar_apis_oficiais()
