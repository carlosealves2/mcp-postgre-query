# MCP PostgreSQL Query Server

Servidor MCP (Model Context Protocol) em Go para consultas a bancos de dados PostgreSQL.

## Requisitos

- Go 1.24.7
- PostgreSQL

## Instalação

```bash
go mod download
```

## Configuração

Configure a conexão com o banco de dados através da variável de ambiente `DATABASE_URL`:

```bash
export DATABASE_URL="postgresql://user:password@localhost:5432/mydb"
```

Ou crie um arquivo `.env` baseado no `.env.example`.

## Uso

Execute o servidor:

```bash
go run main.go
```

## Ferramentas Disponíveis

### 1. query
Executa uma query SQL no banco de dados PostgreSQL.

**Input:**
```json
{
  "query": "SELECT * FROM users LIMIT 10"
}
```

**Output:**
```json
{
  "rows": [...],
  "row_count": 10
}
```

### 2. list_tables
Lista todas as tabelas do banco de dados.

**Output:**
```json
{
  "tables": ["users", "products", "orders"]
}
```

### 3. describe_table
Descreve a estrutura de uma tabela.

**Input:**
```json
{
  "table_name": "users"
}
```

**Output:**
```json
{
  "columns": [
    {
      "name": "id",
      "type": "integer",
      "nullable": false
    },
    {
      "name": "username",
      "type": "character varying",
      "nullable": false
    }
  ]
}
```

## Build

```bash
go build -o mcp-postgresql-server
```

## Configuração no Claude Code

Para usar este servidor MCP no Claude Code, crie um arquivo `.mcp.json` na raiz do projeto:

```json
{
  "mcpServers": {
    "postgresql": {
      "command": "/caminho/completo/para/mcp-postgresql-server",
      "env": {
        "DATABASE_URL": "postgresql://user:password@localhost:5432/database"
      }
    }
  }
}
```

**Importante:**
- Substitua `/caminho/completo/para/mcp-postgresql-server` pelo caminho absoluto do binário compilado
- Configure a `DATABASE_URL` com suas credenciais do PostgreSQL
- O arquivo `.mcp.json` não deve ser commitado (está no `.gitignore`)
- Reinicie o Claude Desktop após criar o arquivo

## Licença

MIT
