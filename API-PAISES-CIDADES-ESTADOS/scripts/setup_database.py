# -*- coding: utf-8 -*-
"""
Script para criar as tabelas no banco de dados MySQL
"""

import mysql.connector
import sys
import time

# Configurações do banco (devem corresponder ao setup_mysql_docker.py)
DB_CONFIG = {
    'host': 'localhost',
    'port': 3306,
    'user': 'root',
    'password': 'api_senha_123',
    'database': 'api_localizacao'
}

SQL_CREATE_TABLES = """
-- Tabela de Países
CREATE TABLE IF NOT EXISTS paises (
    id INT AUTO_INCREMENT PRIMARY KEY,
    nome_pt VARCHAR(100) NOT NULL,
    nome_en VARCHAR(100) NOT NULL,
    codigo_iso2 CHAR(2),
    codigo_iso3 CHAR(3),
    capital VARCHAR(100),
    continente VARCHAR(50),
    moeda VARCHAR(50),
    idiomas VARCHAR(200),
    populacao BIGINT,
    area DECIMAL(15, 2),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_nome_pt (nome_pt),
    INDEX idx_nome_en (nome_en),
    INDEX idx_codigo_iso2 (codigo_iso2)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Tabela de Estados/Províncias
CREATE TABLE IF NOT EXISTS estados (
    id INT AUTO_INCREMENT PRIMARY KEY,
    pais_id INT NOT NULL,
    nome VARCHAR(100) NOT NULL,
    codigo VARCHAR(10),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (pais_id) REFERENCES paises(id) ON DELETE CASCADE,
    INDEX idx_pais_id (pais_id),
    INDEX idx_nome (nome)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Tabela de Cidades
CREATE TABLE IF NOT EXISTS cidades (
    id INT AUTO_INCREMENT PRIMARY KEY,
    estado_id INT NOT NULL,
    pais_id INT NOT NULL,
    nome VARCHAR(100) NOT NULL,
    populacao INT,
    latitude DECIMAL(10, 8),
    longitude DECIMAL(11, 8),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (estado_id) REFERENCES estados(id) ON DELETE CASCADE,
    FOREIGN KEY (pais_id) REFERENCES paises(id) ON DELETE CASCADE,
    INDEX idx_estado_id (estado_id),
    INDEX idx_pais_id (pais_id),
    INDEX idx_nome (nome)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
"""

def criar_tabelas():
    """Cria as tabelas no banco de dados"""
    
    print("="*60)
    print("🗄️  CRIANDO TABELAS NO BANCO DE DADOS")
    print("="*60)
    
    print(f"\n📡 Conectando ao MySQL...")
    print(f"   Host: {DB_CONFIG['host']}:{DB_CONFIG['port']}")
    print(f"   Database: {DB_CONFIG['database']}")
    
    try:
        # Conectar ao MySQL
        conn = mysql.connector.connect(**DB_CONFIG)
        cursor = conn.cursor()
        
        print("✅ Conectado com sucesso!\n")
        
        # Executar comandos SQL
        print("🔨 Criando tabelas...")
        
        # Dividir e executar cada comando
        comandos = [cmd.strip() for cmd in SQL_CREATE_TABLES.split(';') if cmd.strip()]
        
        for i, comando in enumerate(comandos, 1):
            if comando.startswith('--') or not comando:
                continue
            
            # Extrair nome da tabela do comando
            if 'CREATE TABLE' in comando:
                tabela = comando.split('CREATE TABLE IF NOT EXISTS')[1].split('(')[0].strip()
                print(f"   [{i}/{len(comandos)}] Criando tabela: {tabela}")
            
            cursor.execute(comando)
        
        conn.commit()
        
        print("\n✅ Tabelas criadas com sucesso!")
        
        # Verificar tabelas criadas
        print("\n📊 Verificando tabelas criadas:")
        cursor.execute("SHOW TABLES")
        tabelas = cursor.fetchall()
        
        for tabela in tabelas:
            cursor.execute(f"SELECT COUNT(*) FROM {tabela[0]}")
            count = cursor.fetchone()[0]
            print(f"   ✓ {tabela[0]}: {count} registros")
        
        cursor.close()
        conn.close()
        
        print("\n" + "="*60)
        print("🎉 BANCO DE DADOS CONFIGURADO COM SUCESSO!")
        print("="*60)
        print("\n💡 Próximos passos:")
        print("   1. Coletar dados dos países (py atualizar_todos_paises.py)")
        print("   2. Importar dados para o banco (py importar_para_banco.py)")
        print("   3. Testar a API")
        
        return True
        
    except mysql.connector.Error as e:
        print(f"\n❌ Erro ao conectar ao MySQL: {e}")
        print("\n⚠️  Possíveis causas:")
        print("   1. MySQL não está rodando (execute setup_mysql_docker.py)")
        print("   2. Credenciais incorretas")
        print("   3. Banco de dados não existe")
        
        if "Can't connect" in str(e):
            print("\n💡 Solução:")
            print("   1. Abra o Docker Desktop")
            print("   2. Execute: py setup_mysql_docker.py")
            print("   3. Aguarde o MySQL iniciar")
            print("   4. Execute este script novamente")
        
        return False
    
    except Exception as e:
        print(f"\n❌ Erro inesperado: {e}")
        return False

if __name__ == "__main__":
    print("\n" + "="*60)
    print("🗄️  SETUP DO BANCO DE DADOS")
    print("="*60)
    
    # Verificar se módulo mysql-connector está instalado
    try:
        import mysql.connector
    except ImportError:
        print("\n⚠️  Módulo 'mysql-connector-python' não está instalado!")
        print("\n📦 Instalando...")
        import subprocess
        subprocess.run([sys.executable, "-m", "pip", "install", "mysql-connector-python"])
        print("\n✅ Instalado! Execute o script novamente.")
        sys.exit(1)
    
    sucesso = criar_tabelas()
    sys.exit(0 if sucesso else 1)
