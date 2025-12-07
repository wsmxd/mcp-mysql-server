package main

import (
	"database/sql"
	"fmt"
	"strings"

	_ "github.com/go-sql-driver/mysql"
)

type MySQLDatabase struct {
	db *sql.DB
}

func NewMySQLDatabase(dsn string) (*MySQLDatabase, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &MySQLDatabase{db: db}, nil
}

func (m *MySQLDatabase) Close() error {
	return m.db.Close()
}

func (m *MySQLDatabase) Query(query string, args ...any) (string, error) {
	rows, err := m.db.Query(query, args...)
	if err != nil {
		return "", fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	// Get column names
	columns, err := rows.Columns()
	if err != nil {
		return "", fmt.Errorf("failed to get columns: %w", err)
	}

	// Build result string
	var result strings.Builder

	// Header
	result.WriteString(strings.Join(columns, "\t"))
	result.WriteString("\n")
	result.WriteString(strings.Repeat("-", len(columns)*15))
	result.WriteString("\n")

	// Rows
	values := make([]any, len(columns))
	valuePtrs := make([]any, len(columns))
	for i := range values {
		valuePtrs[i] = &values[i]
	}

	rowCount := 0
	for rows.Next() {
		err := rows.Scan(valuePtrs...)
		if err != nil {
			return "", fmt.Errorf("failed to scan row: %w", err)
		}

		rowData := make([]string, len(columns))
		for i, val := range values {
			if val == nil {
				rowData[i] = "NULL"
			} else {
				rowData[i] = fmt.Sprintf("%v", val)
			}
		}
		result.WriteString(strings.Join(rowData, "\t"))
		result.WriteString("\n")
		rowCount++
	}

	result.WriteString(fmt.Sprintf("\n%d row(s) returned", rowCount))

	return result.String(), nil
}

func (m *MySQLDatabase) Execute(query string, args ...any) (string, error) {
	result, err := m.db.Exec(query, args...)
	if err != nil {
		return "", fmt.Errorf("execute failed: %w", err)
	}

	affected, _ := result.RowsAffected()
	lastID, _ := result.LastInsertId()

	return fmt.Sprintf("Query executed successfully.\nRows affected: %d\nLast insert ID: %d", affected, lastID), nil
}

func (m *MySQLDatabase) ListTables() (string, error) {
	query := "SHOW TABLES"
	rows, err := m.db.Query(query)
	if err != nil {
		return "", fmt.Errorf("failed to list tables: %w", err)
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var table string
		if err := rows.Scan(&table); err != nil {
			return "", err
		}
		tables = append(tables, table)
	}

	if len(tables) == 0 {
		return "No tables found in database", nil
	}

	return fmt.Sprintf("Tables:\n- %s", strings.Join(tables, "\n- ")), nil
}

func (m *MySQLDatabase) DescribeTable(tableName string) (string, error) {
	query := fmt.Sprintf("DESCRIBE %s", tableName)
	rows, err := m.db.Query(query)
	if err != nil {
		return "", fmt.Errorf("failed to describe table: %w", err)
	}
	defer rows.Close()

	var result strings.Builder
	result.WriteString(fmt.Sprintf("Table: %s\n\n", tableName))
	result.WriteString("Field\tType\tNull\tKey\tDefault\tExtra\n")
	result.WriteString(strings.Repeat("-", 80))
	result.WriteString("\n")

	for rows.Next() {
		var field, colType, null, key string
		var def, extra sql.NullString

		err := rows.Scan(&field, &colType, &null, &key, &def, &extra)
		if err != nil {
			return "", err
		}

		defVal := "NULL"
		if def.Valid {
			defVal = def.String
		}
		extraVal := ""
		if extra.Valid {
			extraVal = extra.String
		}

		result.WriteString(fmt.Sprintf("%s\t%s\t%s\t%s\t%s\t%s\n",
			field, colType, null, key, defVal, extraVal))
	}

	return result.String(), nil
}
