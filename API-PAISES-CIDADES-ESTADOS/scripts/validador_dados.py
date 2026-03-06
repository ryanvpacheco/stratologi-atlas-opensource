# -*- coding: utf-8 -*-
"""
Validador de dados coletados
"""

import json
import os
from datetime import datetime

def validar_dados(arquivo='../dados-localizacao.json'):
    """Valida completude e qualidade dos dados"""
    
    if not os.path.exists(arquivo):
        print(f"❌ Arquivo não encontrado: {arquivo}")
        return
    
    with open(arquivo, 'r', encoding='utf-8') as f:
        dados = json.load(f)
    
    print("="*70)
    print("📊 RELATÓRIO DE VALIDAÇÃO DE DADOS")
    print("="*70)
    
    # Informações gerais
    print(f"\n📋 Informações Gerais:")
    print(f"  • Versão: {dados.get('version', 'N/A')}")
    print(f"  • Última atualização: {dados.get('lastUpdate', 'N/A')}")
    print(f"  • Fonte primária: {dados.get('sources', {}).get('primary', 'N/A')}")
    
    # Estatísticas gerais
    print(f"\n✅ Estatísticas:")
    print(f"  • Total de países esperados: {dados.get('totalCountries', 0)}")
    print(f"  • Total de países processados: {len(dados.get('countries', {}))}")
    print(f"  • Total de estados/províncias: {dados.get('totalStates', 0):,}")
    print(f"  • Total de cidades: {dados.get('totalCities', 0):,}")
    
    # Calcular cobertura
    paises_processados = len(dados.get('countries', {}))
    paises_esperados = dados.get('totalCountries', 196)
    cobertura = (paises_processados / paises_esperados * 100) if paises_esperados > 0 else 0
    
    print(f"\n📈 Cobertura: {cobertura:.1f}% ({paises_processados}/{paises_esperados} países)")
    
    # Análise de qualidade
    paises_vazios = []
    paises_incompletos = []
    paises_completos = []
    
    qualidade_stats = {
        'complete': 0,
        'partial': 0,
        'minimal': 0
    }
    
    fonte_stats = {}
    
    for pais, info in dados.get('countries', {}).items():
        metadata = info.get('metadata', {})
        qualidade = metadata.get('dataQuality', 'unknown')
        fonte = metadata.get('source', 'unknown')
        total_cidades = metadata.get('totalCities', 0)
        
        # Estatísticas de qualidade
        if qualidade in qualidade_stats:
            qualidade_stats[qualidade] += 1
        
        # Estatísticas de fonte
        fonte_stats[fonte] = fonte_stats.get(fonte, 0) + 1
        
        # Classificar países
        if not info.get('states'):
            paises_vazios.append(pais)
        elif total_cidades < 10:
            paises_incompletos.append((pais, total_cidades))
        else:
            paises_completos.append((pais, total_cidades))
    
    # Qualidade dos dados
    print(f"\n🎯 Qualidade dos Dados:")
    print(f"  • Completos: {qualidade_stats['complete']} países")
    print(f"  • Parciais: {qualidade_stats['partial']} países")
    print(f"  • Mínimos: {qualidade_stats['minimal']} países")
    
    # Fontes de dados
    print(f"\n📡 Fontes de Dados:")
    for fonte, count in sorted(fonte_stats.items(), key=lambda x: x[1], reverse=True):
        print(f"  • {fonte}: {count} países")
    
    # Países sem dados
    if paises_vazios:
        print(f"\n⚠️  Países sem dados ({len(paises_vazios)}):")
        for p in sorted(paises_vazios)[:20]:  # Mostrar apenas os primeiros 20
            print(f"    • {p}")
        if len(paises_vazios) > 20:
            print(f"    ... e mais {len(paises_vazios) - 20} países")
    
    # Países com poucos dados
    if paises_incompletos:
        print(f"\n⚠️  Países com poucos dados (<10 cidades) - {len(paises_incompletos)}:")
        for p, total in sorted(paises_incompletos, key=lambda x: x[1])[:10]:
            print(f"    • {p}: {total} cidades")
        if len(paises_incompletos) > 10:
            print(f"    ... e mais {len(paises_incompletos) - 10} países")
    
    # Top 10 países por número de cidades
    print(f"\n🏆 Top 10 países por número de cidades:")
    top_paises = sorted(
        [(pais, info['metadata']['totalCities']) 
         for pais, info in dados.get('countries', {}).items()],
        key=lambda x: x[1],
        reverse=True
    )[:10]
    
    for i, (pais, total) in enumerate(top_paises, 1):
        print(f"  {i:2d}. {pais}: {total:,} cidades")
    
    # Média de cidades por país
    if paises_processados > 0:
        media_cidades = dados.get('totalCities', 0) / paises_processados
        print(f"\n📊 Média de cidades por país: {media_cidades:.1f}")
    
    # Recomendações
    print(f"\n💡 Recomendações:")
    if paises_vazios:
        print(f"  • Reprocessar {len(paises_vazios)} países sem dados")
    if paises_incompletos:
        print(f"  • Verificar {len(paises_incompletos)} países com poucos dados")
    if cobertura < 100:
        print(f"  • Processar {paises_esperados - paises_processados} países restantes")
    if cobertura == 100 and not paises_vazios and not paises_incompletos:
        print(f"  ✅ Dados completos e de boa qualidade!")
    
    print(f"\n{'='*70}\n")
    
    # Retornar estatísticas
    return {
        'total_paises': paises_processados,
        'cobertura': cobertura,
        'paises_vazios': len(paises_vazios),
        'paises_incompletos': len(paises_incompletos),
        'paises_completos': len(paises_completos)
    }

if __name__ == "__main__":
    validar_dados()
