# -*- coding: utf-8 -*-
"""
Script para configurar MySQL via Docker
"""

import subprocess
import time
import sys

def executar_comando(comando, descricao):
    """Executa um comando e mostra o resultado"""
    print(f"\n{'='*60}")
    print(f"🔧 {descricao}")
    print(f"{'='*60}")
    print(f"Comando: {comando}\n")
    
    try:
        resultado = subprocess.run(
            comando,
            shell=True,
            capture_output=True,
            text=True,
            timeout=30
        )
        
        if resultado.returncode == 0:
            print("✅ Sucesso!")
            if resultado.stdout:
                print(resultado.stdout)
            return True
        else:
            print("❌ Erro!")
            if resultado.stderr:
                print(resultado.stderr)
            return False
    except subprocess.TimeoutExpired:
        print("⏱️ Timeout - comando demorou muito")
        return False
    except Exception as e:
        print(f"❌ Erro: {e}")
        return False

def verificar_docker():
    """Verifica se Docker está rodando"""
    print("\n" + "="*60)
    print("🐳 VERIFICANDO DOCKER")
    print("="*60)
    
    # Verificar versão
    resultado = subprocess.run(
        "docker --version",
        shell=True,
        capture_output=True,
        text=True
    )
    
    if resultado.returncode == 0:
        print(f"✅ Docker instalado: {resultado.stdout.strip()}")
    else:
        print("❌ Docker não está instalado!")
        return False
    
    # Verificar se está rodando
    resultado = subprocess.run(
        "docker ps",
        shell=True,
        capture_output=True,
        text=True
    )
    
    if resultado.returncode == 0:
        print("✅ Docker está rodando!")
        return True
    else:
        print("\n⚠️  Docker Desktop não está rodando!")
        print("\n📝 Por favor:")
        print("  1. Abra o Docker Desktop")
        print("  2. Aguarde até aparecer 'Engine running'")
        print("  3. Execute este script novamente")
        return False

def setup_mysql():
    """Configura MySQL no Docker"""
    
    if not verificar_docker():
        return False
    
    # Configurações
    CONTAINER_NAME = "mysql-api-localizacao"
    MYSQL_ROOT_PASSWORD = "api_senha_123"
    MYSQL_DATABASE = "api_localizacao"
    MYSQL_PORT = "3306"
    
    print("\n" + "="*60)
    print("📦 CONFIGURAÇÕES DO MYSQL")
    print("="*60)
    print(f"Container: {CONTAINER_NAME}")
    print(f"Database: {MYSQL_DATABASE}")
    print(f"Usuário: root")
    print(f"Senha: {MYSQL_ROOT_PASSWORD}")
    print(f"Porta: {MYSQL_PORT}")
    
    # Verificar se container já existe
    print("\n🔍 Verificando containers existentes...")
    resultado = subprocess.run(
        f'docker ps -a --filter "name={CONTAINER_NAME}" --format "{{{{.Names}}}}"',
        shell=True,
        capture_output=True,
        text=True
    )
    
    if CONTAINER_NAME in resultado.stdout:
        print(f"⚠️  Container '{CONTAINER_NAME}' já existe!")
        resposta = input("\nDeseja remover e recriar? (s/N): ")
        if resposta.lower() == 's':
            executar_comando(
                f"docker rm -f {CONTAINER_NAME}",
                "Removendo container antigo"
            )
        else:
            print("\n✅ Usando container existente")
            executar_comando(
                f"docker start {CONTAINER_NAME}",
                "Iniciando container"
            )
            return True
    
    # Criar container MySQL
    comando = f"""docker run --name {CONTAINER_NAME} \
-e MYSQL_ROOT_PASSWORD={MYSQL_ROOT_PASSWORD} \
-e MYSQL_DATABASE={MYSQL_DATABASE} \
-p {MYSQL_PORT}:3306 \
-d mysql:8.0"""
    
    if not executar_comando(comando, "Criando container MySQL"):
        return False
    
    # Aguardar MySQL iniciar
    print("\n⏳ Aguardando MySQL iniciar (30 segundos)...")
    for i in range(30, 0, -1):
        print(f"   {i} segundos...", end='\r')
        time.sleep(1)
    print("\n")
    
    # Verificar se está rodando
    if executar_comando(
        f"docker ps --filter name={CONTAINER_NAME}",
        "Verificando status do container"
    ):
        print("\n" + "="*60)
        print("🎉 MYSQL CONFIGURADO COM SUCESSO!")
        print("="*60)
        print("\n📝 Credenciais de conexão:")
        print(f"  Host: localhost")
        print(f"  Porta: {MYSQL_PORT}")
        print(f"  Database: {MYSQL_DATABASE}")
        print(f"  Usuário: root")
        print(f"  Senha: {MYSQL_ROOT_PASSWORD}")
        print("\n💡 Próximos passos:")
        print("  1. Criar as tabelas (executar setup_database.py)")
        print("  2. Coletar dados dos países")
        print("  3. Importar dados para o banco")
        return True
    
    return False

if __name__ == "__main__":
    print("="*60)
    print("🐳 SETUP MYSQL COM DOCKER")
    print("="*60)
    
    sucesso = setup_mysql()
    sys.exit(0 if sucesso else 1)
