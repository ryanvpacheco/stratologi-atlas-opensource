# -*- coding: utf-8 -*-
"""
Script de teste para verificar se a API do GeoNames está funcionando
"""

import requests
import sys

def testar_geonames():
    """Testa a conexão com a API do GeoNames"""
    
    username = "apiconsultaenderec"
    
    print("=" * 60)
    print("🧪 TESTE DE CONEXÃO COM GEONAMES API")
    print("=" * 60)
    print(f"\nUsername: {username}")
    
    # Teste 1: Buscar informações de um país simples (Brasil)
    print("\n📡 Teste 1: Buscando informações do Brasil...")
    url = f"http://api.geonames.org/countryInfoJSON?country=BR&username={username}"
    
    try:
        response = requests.get(url, timeout=10)
        print(f"Status Code: {response.status_code}")
        
        if response.status_code == 200:
            data = response.json()
            print("✅ SUCESSO! API está funcionando!")
            print(f"Resposta: {data}")
            return True
        elif response.status_code == 401:
            print("❌ ERRO 401: Não autorizado")
            print("\n⚠️  Possíveis causas:")
            print("  1. Web Services ainda não foram ativados")
            print("  2. Ativação ainda está sendo processada (aguarde 5-10 min)")
            print("  3. Username incorreto")
            print("\n🔧 Solução:")
            print("  1. Acesse: https://www.geonames.org/manageaccount")
            print("  2. Verifique se 'Free Web Services' está ENABLED")
            print("  3. Se acabou de ativar, aguarde alguns minutos")
            return False
        else:
            print(f"❌ ERRO {response.status_code}: {response.text}")
            return False
            
    except Exception as e:
        print(f"❌ ERRO na requisição: {e}")
        return False

if __name__ == "__main__":
    sucesso = testar_geonames()
    sys.exit(0 if sucesso else 1)
