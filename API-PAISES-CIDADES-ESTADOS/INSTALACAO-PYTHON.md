# Guia de Instalação - Python

## ⚠️ Python Necessário

Os scripts de coleta de dados requerem Python 3.7 ou superior.

## 📥 Instalação do Python no Windows

### Opção 1: Microsoft Store (Recomendado)

1. Abra a Microsoft Store
2. Busque por "Python 3.12"
3. Clique em "Obter" ou "Instalar"
4. Aguarde a instalação

### Opção 2: Download Oficial

1. Acesse: https://www.python.org/downloads/
2. Baixe a versão mais recente (Python 3.12+)
3. Execute o instalador
4. **IMPORTANTE**: Marque a opção "Add Python to PATH"
5. Clique em "Install Now"

## ✅ Verificar Instalação

Abra um novo terminal PowerShell e execute:

```powershell
python --version
```

Deve exibir algo como: `Python 3.12.0`

## 📦 Instalar Dependências

Após instalar o Python:

```powershell
cd scripts
pip install requests
```

## 🚀 Executar Scripts

```powershell
# Coletar dados de todos os países
python atualizar_todos_paises.py

# Validar dados coletados
python validador_dados.py

# Testar parser de países
python parser_paises.py
```

## 🔧 Solução de Problemas

### "Python was not found"

- Reinicie o terminal após instalar o Python
- Verifique se marcou "Add Python to PATH" durante instalação
- Tente usar `python3` ao invés de `python`

### "pip is not recognized"

```powershell
python -m pip install requests
```

### Erro de permissão

Execute o PowerShell como Administrador.

## 📚 Recursos

- Documentação Python: https://docs.python.org/pt-br/3/
- Tutorial Python: https://docs.python.org/pt-br/3/tutorial/
