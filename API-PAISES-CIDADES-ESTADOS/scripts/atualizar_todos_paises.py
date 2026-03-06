# -*- coding: utf-8 -*-
"""
Script principal para atualizar dados de todos os países do mundo
"""

import json
import os
from datetime import datetime
from parser_paises import parse_paises_do_mundo
from coletor_geonames import ColetorGeoNames
from coletor_apis_oficiais import ColetorAPIsOficiais

def atualizar_todos_paises(arquivo_paises='../PAISES-DO-MUNDO', arquivo_saida='../dados-localizacao.json'):
    """
    Atualiza dados de todos os países do mundo
    
    Args:
        arquivo_paises: Caminho para o arquivo PAISES-DO-MUNDO
        arquivo_saida: Caminho para salvar o JSON final
    """
    
    print("="*70)
    print("🌍 COLETOR DE DADOS DE PAÍSES DO MUNDO")
    print("="*70)
    
    # Parsear lista de países
    print("\n📋 Carregando lista de países...")
    paises = parse_paises_do_mundo(arquivo_paises)
    print(f"✅ {len(paises)} países carregados")
    
    # Inicializar coletores
    coletor_geo = ColetorGeoNames()
    coletor_oficial = ColetorAPIsOficiais()
    
    # Estrutura base
    dados_completos = {
        "version": "2.0.0",
        "lastUpdate": datetime.now().isoformat(),
        "totalCountries": len(paises),
        "totalStates": 0,
        "totalCities": 0,
        "sources": {
            "primary": "GeoNames API",
            "secondary": "Official Government APIs",
            "fallback": "Manual Data"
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
    
    # Processar cada país
    print(f"\n{'='*70}")
    print("🚀 INICIANDO COLETA DE DADOS")
    print(f"{'='*70}\n")
    
    paises_processados = 0
    paises_com_erro = []
    
    for i, pais in enumerate(paises, 1):
        # Pular se já foi processado
        if pais['nome_pt'] in dados_completos["countries"]:
            print(f"[{i}/{len(paises)}] ⏭️  {pais['nome_pt']} - Já processado, pulando...")
            continue
        
        print(f"\n{'='*70}")
        print(f"[{i}/{len(paises)}] {pais['nome_pt']} ({pais['iso2']})")
        print(f"{'='*70}")
        
        try:
            dados_pais = None
            
            # Tentar API oficial primeiro (países prioritários)
            if pais['iso2'] == 'BR':
                dados_pais = coletor_oficial.coletar_brasil()
            elif pais['iso2'] == 'AR':
                dados_pais = coletor_oficial.coletar_argentina()
            elif pais['iso2'] == 'FR':
                dados_pais = coletor_oficial.coletar_franca()
            
            # Se não tem API oficial ou falhou, usar GeoNames
            if dados_pais is None:
                dados_pais = coletor_geo.processar_pais(
                    pais['iso2'], 
                    pais['nome_pt'], 
                    pais['nome_en']
                )
            
            # Adicionar aos dados completos
            if dados_pais:
                dados_completos["countries"][pais['nome_pt']] = dados_pais
                dados_completos["totalStates"] += dados_pais["metadata"]["totalStates"]
                dados_completos["totalCities"] += dados_pais["metadata"]["totalCities"]
                paises_processados += 1
                
                print(f"✅ Concluído: {dados_pais['metadata']['totalCities']} cidades em {dados_pais['metadata']['totalStates']} divisões")
            else:
                print(f"⚠️  Nenhum dado coletado para {pais['nome_pt']}")
                paises_com_erro.append(pais['nome_pt'])
            
            # Salvar progresso a cada 10 países
            if paises_processados % 10 == 0:
                salvar_dados(dados_completos, arquivo_saida)
                print(f"\n💾 Progresso salvo: {paises_processados} países novos processados")
        
        except Exception as e:
            print(f"❌ Erro ao processar {pais['nome_pt']}: {e}")
            paises_com_erro.append(pais['nome_pt'])
            continue
    
    # Atualizar totais finais
    dados_completos["lastUpdate"] = datetime.now().isoformat()
    
    # Salvar dados finais
    salvar_dados(dados_completos, arquivo_saida)
    
    # Relatório final
    print(f"\n{'='*70}")
    print("🎉 COLETA CONCLUÍDA!")
    print(f"{'='*70}")
    print(f"\n📊 Estatísticas:")
    print(f"  • Total de países: {len(dados_completos['countries'])}/{dados_completos['totalCountries']}")
    print(f"  • Total de estados/províncias: {dados_completos['totalStates']}")
    print(f"  • Total de cidades: {dados_completos['totalCities']}")
    print(f"  • Países processados nesta execução: {paises_processados}")
    
    if paises_com_erro:
        print(f"\n⚠️  Países com erro ({len(paises_com_erro)}):")
        for p in paises_com_erro:
            print(f"    • {p}")
    
    print(f"\n✅ Dados salvos em: {arquivo_saida}")
    print(f"{'='*70}\n")

def salvar_dados(dados, arquivo):
    """Salva dados no arquivo JSON"""
    try:
        with open(arquivo, 'w', encoding='utf-8') as f:
            json.dump(dados, f, ensure_ascii=False, indent=2)
    except Exception as e:
        print(f"❌ Erro ao salvar dados: {e}")

if __name__ == "__main__":
    import sys
    
    # Verificar se username do GeoNames foi configurado
    from config_apis import GEONAMES_USERNAME
    
    if GEONAMES_USERNAME == "seu_username":
        print("\n" + "="*70)
        print("⚠️  ATENÇÃO: Configure seu username do GeoNames!")
        print("="*70)
        print("\n1. Registre-se gratuitamente em: https://www.geonames.org/login")
        print("2. Edite o arquivo config_apis.py")
        print("3. Altere GEONAMES_USERNAME para seu username\n")
        
        resposta = input("Deseja continuar mesmo assim? (s/N): ")
        if resposta.lower() != 's':
            print("\n❌ Execução cancelada.")
            sys.exit(1)
    
    # Executar coleta
    atualizar_todos_paises()
