# Guia de Instalação - MySQL

## 🎯 Opções de Instalação

Você tem 3 opções principais para rodar MySQL no Windows:

### ⭐ Opção 1: XAMPP (Recomendado - Mais Fácil)

**Vantagens:**
- ✅ Instala MySQL + PHP + Apache juntos
- ✅ Interface gráfica simples
- ✅ Não precisa configurar nada
- ✅ Ideal para desenvolvimento

**Instalação:**
1. Baixe: https://www.apachefriends.org/download.html
2. Execute o instalador
3. Marque: Apache, MySQL, PHP, phpMyAdmin
4. Instale em `C:\xampp`
5. Abra o XAMPP Control Panel
6. Clique em "Start" para MySQL e Apache

**Credenciais padrão:**
- Host: `localhost`
- Usuário: `root`
- Senha: *(vazio)*
- Porta: `3306`

---

### 🔧 Opção 2: MySQL Community Server

**Vantagens:**
- ✅ Instalação oficial do MySQL
- ✅ Mais leve (só MySQL)
- ✅ Melhor para produção

**Instalação:**
1. Baixe: https://dev.mysql.com/downloads/mysql/
2. Escolha: "MySQL Installer for Windows"
3. Execute o instalador
4. Escolha: "Developer Default"
5. Configure senha do root
6. Finalize a instalação

---

### 🐳 Opção 3: Docker (Para Desenvolvedores)

**Vantagens:**
- ✅ Isolado do sistema
- ✅ Fácil de remover
- ✅ Configuração via código

**Instalação:**
1. Instale Docker Desktop: https://www.docker.com/products/docker-desktop
2. Execute no PowerShell:

```powershell
docker run --name mysql-api -e MYSQL_ROOT_PASSWORD=senha123 -p 3306:3306 -d mysql:8.0
```

**Credenciais:**
- Host: `localhost`
- Usuário: `root`
- Senha: `senha123`
- Porta: `3306`

---

## 🚀 Após a Instalação

### 1. Verificar se MySQL está rodando

**XAMPP:**
- Abra XAMPP Control Panel
- MySQL deve estar com status "Running" (verde)

**MySQL Server:**
```powershell
# Verificar serviço
Get-Service MySQL*
```

**Docker:**
```powershell
docker ps
```

### 2. Testar conexão

```powershell
# Se instalou MySQL Server ou XAMPP
mysql -u root -p
```

### 3. Criar o banco de dados

Depois que o MySQL estiver rodando, vou criar um script para:
1. Criar o banco `api_localizacao`
2. Criar as tabelas (países, estados, cidades)
3. Configurar os índices

---

## 🤔 Qual escolher?

| Situação | Recomendação |
|----------|--------------|
| Primeira vez com MySQL | **XAMPP** |
| Já tem experiência | **MySQL Server** |
| Usa Docker | **Docker** |
| Quer testar rápido | **XAMPP** |

---

## 📝 Próximos Passos

Após instalar o MySQL:
1. ✅ Verificar se está rodando
2. ✅ Anotar as credenciais (usuário, senha)
3. ✅ Criar o banco de dados
4. ✅ Coletar dados dos países
5. ✅ Importar dados para o banco
6. ✅ Testar a API

---

## ❓ Dúvidas Comuns

**"Porta 3306 já está em uso"**
- Outro MySQL já está rodando
- Mude a porta ou pare o outro serviço

**"Access denied for user 'root'"**
- Senha incorreta
- Tente sem senha (deixe em branco)

**"Can't connect to MySQL server"**
- MySQL não está rodando
- Verifique o serviço/XAMPP
