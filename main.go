package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var dbConn *pgx.Conn

// QueryInput define os parâmetros de entrada para a ferramenta de query
type QueryInput struct {
	Query string `json:"query"`
}

// QueryOutput define o resultado da query
type QueryOutput struct {
	Rows    []map[string]interface{} `json:"rows"`
	RowCount int                     `json:"row_count"`
}

// ListTablesOutput define o resultado da listagem de tabelas
type ListTablesOutput struct {
	Tables []string `json:"tables"`
}

// DescribeTableInput define os parâmetros para descrever uma tabela
type DescribeTableInput struct {
	TableName string `json:"table_name"`
}

// DescribeTableOutput define o resultado da descrição de uma tabela
type DescribeTableOutput struct {
	Columns []ColumnInfo `json:"columns"`
}

type ColumnInfo struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Nullable bool   `json:"nullable"`
}

// ExecuteQuery executa uma query SQL no PostgreSQL
func ExecuteQuery(ctx context.Context, req *mcp.CallToolRequest, input QueryInput) (*mcp.CallToolResult, QueryOutput, error) {
	rows, err := dbConn.Query(ctx, input.Query)
	if err != nil {
		return nil, QueryOutput{}, fmt.Errorf("error executing query: %w", err)
	}
	defer rows.Close()

	var results []map[string]interface{}
	fieldDescriptions := rows.FieldDescriptions()

	for rows.Next() {
		values, err := rows.Values()
		if err != nil {
			return nil, QueryOutput{}, fmt.Errorf("error reading row: %w", err)
		}

		row := make(map[string]interface{})
		for i, value := range values {
			row[string(fieldDescriptions[i].Name)] = value
		}
		results = append(results, row)
	}

	if err := rows.Err(); err != nil {
		return nil, QueryOutput{}, fmt.Errorf("error iterating rows: %w", err)
	}

	output := QueryOutput{
		Rows:     results,
		RowCount: len(results),
	}

	resultJSON, _ := json.Marshal(output)
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: string(resultJSON),
			},
		},
	}, output, nil
}

// ListTables lista todas as tabelas do banco de dados
func ListTables(ctx context.Context, req *mcp.CallToolRequest, input struct{}) (*mcp.CallToolResult, ListTablesOutput, error) {
	query := `
		SELECT table_name
		FROM information_schema.tables
		WHERE table_schema = 'public'
		ORDER BY table_name
	`

	rows, err := dbConn.Query(ctx, query)
	if err != nil {
		return nil, ListTablesOutput{}, fmt.Errorf("error listing tables: %w", err)
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var tableName string
		if err := rows.Scan(&tableName); err != nil {
			return nil, ListTablesOutput{}, fmt.Errorf("error reading table name: %w", err)
		}
		tables = append(tables, tableName)
	}

	output := ListTablesOutput{Tables: tables}
	resultJSON, _ := json.Marshal(output)

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: string(resultJSON),
			},
		},
	}, output, nil
}

// DescribeTable descreve a estrutura de uma tabela
func DescribeTable(ctx context.Context, req *mcp.CallToolRequest, input DescribeTableInput) (*mcp.CallToolResult, DescribeTableOutput, error) {
	query := `
		SELECT
			column_name,
			data_type,
			is_nullable
		FROM information_schema.columns
		WHERE table_schema = 'public' AND table_name = $1
		ORDER BY ordinal_position
	`

	rows, err := dbConn.Query(ctx, query, input.TableName)
	if err != nil {
		return nil, DescribeTableOutput{}, fmt.Errorf("error describing table: %w", err)
	}
	defer rows.Close()

	var columns []ColumnInfo
	for rows.Next() {
		var col ColumnInfo
		var nullable string
		if err := rows.Scan(&col.Name, &col.Type, &nullable); err != nil {
			return nil, DescribeTableOutput{}, fmt.Errorf("error reading column info: %w", err)
		}
		col.Nullable = nullable == "YES"
		columns = append(columns, col)
	}

	output := DescribeTableOutput{Columns: columns}
	resultJSON, _ := json.Marshal(output)

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: string(resultJSON),
			},
		},
	}, output, nil
}

func main() {
	// Conectar ao PostgreSQL usando variáveis de ambiente
	connString := os.Getenv("DATABASE_URL")
	if connString == "" {
		log.Fatal("DATABASE_URL environment variable is required")
	}

	var err error
	dbConn, err = pgx.Connect(context.Background(), connString)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}
	defer dbConn.Close(context.Background())

	// Criar servidor MCP
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "postgresql-query-server",
		Version: "1.0.0",
	}, nil)

	// Adicionar ferramentas
	mcp.AddTool(server, &mcp.Tool{
		Name:        "query",
		Description: "Execute a SQL query on the PostgreSQL database",
	}, ExecuteQuery)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_tables",
		Description: "List all tables in the database",
	}, ListTables)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "describe_table",
		Description: "Describe the structure of a table",
	}, DescribeTable)

	// Executar servidor usando stdio transport
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatalf("Server error: %v\n", err)
	}
}
