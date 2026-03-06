# 🐳 Setup MySQL com Docker - Guia Rápido

## 📋 Passo a Passo

### 1️⃣ Abrir Docker Desktop

Antes de tudo, certifique-se que o **Docker Desktop** está aberto e rodando:
- Procure o ícone do Docker na barra de tarefas
- Deve mostrar "Engine running" (verde)

---

### 2️⃣ Criar Container MySQL

Execute o script de setup:

```powershell
cd scripts
py setup_mysql_docker.py
```

**O que este script faz:**
- ✅ Verifica se Docker está rodando
- ✅ Cria um container MySQL chamado `mysql-api-localizacao`
- ✅ Configura senha e banco de dados
- ✅ Expõe a porta 3306

**Credenciais criadas:**
- **Host:** localhost
- **Porta:** 3306
- **Database:** api_localizacao
- **Usuário:** root
- **Senha:** api_senha_123

---

### 3️⃣ Criar Tabelas

Após o container estar rodando, crie as tabelas:

```powershell
py setup_database.py
```

**O que este script faz:**
- ✅ Conecta ao MySQL
- ✅ Cria tabela `paises`
- ✅ Cria tabela `estados`
- ✅ Cria tabela `cidades`
- ✅ Configura índices e relacionamentos

---

### 4️⃣ Verificar Status

Para verificar se o container está rodando:

```powershell
docker ps
```

Você deve ver algo como:
```
CONTAINER ID   IMAGE       STATUS         PORTS                    NAMES
abc123...      mysql:8.0   Up 2 minutes   0.0.0.0:3306->3306/tcp   mysql-api-localizacao
```

---

## 🔧 Comandos Úteis

### Parar o MySQL
```powershell
docker stop mysql-api-localizacao
```

### Iniciar o MySQL
```powershell
docker start mysql-api-localizacao
```

### Ver logs do MySQL
```powershell
docker logs mysql-api-localizacao
```

### Acessar o MySQL via terminal
```powershell
docker exec -it mysql-api-localizacao mysql -uroot -papi_senha_123
```

### Remover o container (cuidado!)
```powershell
docker rm -f mysql-api-localizacao
```

---

## ❓ Problemas Comuns

### "Error during connect"
- **Causa:** Docker Desktop não está rodando
- **Solução:** Abra o Docker Desktop e aguarde iniciar

### "Port 3306 is already allocated"
- **Causa:** Outro MySQL já está usando a porta 3306
- **Solução:** Pare o outro MySQL ou use outra porta

### "Access denied for user 'root'"
- **Causa:** Senha incorreta
- **Solução:** Use a senha: `api_senha_123`

---

## 📊 Próximos Passos

Após configurar o MySQL:

1. ✅ **Coletar dados dos países**
   ```powershell
   py atualizar_todos_paises.py
   ```

2. ✅ **Importar para o banco**
   ```powershell
   py importar_para_banco.py
   ```

3. ✅ **Testar a API**
   - Iniciar servidor PHP
   - Fazer requisições de teste
