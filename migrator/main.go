package main

import (
	"database/sql"
	"fmt"
	"log"
	"strings"

	_ "github.com/lib/pq"
	_ "github.com/mattn/go-sqlite3"
)

func main() {
	// SQLite configuration
	sqliteDBPath := "./database.db" // Change to your SQLite database path
	sqliteConnStr := fmt.Sprintf("file:%s?cache=shared&mode=ro", sqliteDBPath)

	// PostgreSQL configuration
	postgresConnStr := "postgres://andy:12345678@77.105.185.201:5432/legacy?sslmode=disable" // Update with your credentials

	// Open SQLite connection
	sqliteDB, err := sql.Open("sqlite3", sqliteConnStr)
	if err != nil {
		log.Fatalf("Failed to connect to SQLite: %v", err)
	}
	defer sqliteDB.Close()

	// Open PostgreSQL connection
	postgresDB, err := sql.Open("postgres", postgresConnStr)
	if err != nil {
		log.Fatalf("Failed to connect to PostgreSQL: %v", err)
	}
	defer postgresDB.Close()
	copyTable(sqliteDB, postgresDB, "users")
	copyTable(sqliteDB, postgresDB, "documents")
	copyTable(sqliteDB, postgresDB, "balances")
	copyTable(sqliteDB, postgresDB, "balance_operations")
	copyTable(sqliteDB, postgresDB, "aggregators")
	copyTable(sqliteDB, postgresDB, "withdrawals")
	copyTable(sqliteDB, postgresDB, "support_topics")
	// Example: Copy data from "source_table" in SQLite to "target_table" in PostgreSQL

}

// Helper function to generate placeholders for prepared statements
func placeholders(n int) string {
	placeholders := make([]string, n)
	for i := 0; i < n; i++ {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
	}
	return strings.Join(placeholders, ",")
}

// Helper function to convert column names to a comma-separated string
func columnsToString(columns []string) string {
	return strings.Join(columns, ",")
}

func copyTable(sqliteDB *sql.DB, postgresDB *sql.DB, tableName string) {
	sourceTable := tableName
	targetTable := sourceTable

	fmt.Printf("Copying %s... \n", tableName)
	// Retrieve data from SQLite
	var query string
	if tableName == "users" {
		query = fmt.Sprintf("SELECT * FROM %s;", sourceTable)
	} else if tableName == "withdrawals" {
		query = fmt.Sprintf("SELECT * FROM %s where client_id != 1;", sourceTable)
	} else if tableName == "support_topics" {
		query = fmt.Sprintf("SELECT * FROM %s where user_id != 10;", sourceTable)
	} else {
		query = fmt.Sprintf("SELECT * FROM %s where user_id != 1;", sourceTable)
	}
	rows, err := sqliteDB.Query(query)
	if err != nil {
		log.Fatalf("Failed to query SQLite: %v, %s", err, query)
	}
	defer rows.Close()

	// Get column names for dynamic processing
	columns, err := rows.Columns()
	if err != nil {
		log.Fatalf("Failed to get columns: %v", err)
	}

	// Prepare a query for inserting data into PostgreSQL
	insertQuery := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s) ON CONFLICT DO NOTHING",
		targetTable,
		columnsToString(columns),
		placeholders(len(columns)),
	)

	// tx, err := postgresDB.Begin()
	// if err != nil {
	// 	log.Fatalf("Failed to begin transaction: %v", err)
	// }
	// defer tx.Rollback()

	// stmt, err := tx.Prepare(insertQuery)
	// fmt.Println(insertQuery)
	// if err != nil {
	// 	log.Fatalf("Failed to prepare statement: %v", err)
	// }
	// defer stmt.Close()

	// Copy rows to PostgreSQL
	i := 0
	for rows.Next() {
		i++
		fmt.Printf("Copying row %d\n", i)
		values := make([]interface{}, len(columns))
		pointers := make([]interface{}, len(values))
		for i := range values {
			pointers[i] = &values[i]
		}

		if err := rows.Scan(pointers...); err != nil {
			log.Fatalf("Failed to scan row: %v", err)
		}

		if _, err := postgresDB.Exec(insertQuery, values...); err != nil {
			log.Printf("Failed to insert row: %v", err, values)
		}
	}

	if err := rows.Err(); err != nil {
		log.Fatalf("Error while iterating rows: %v", err)
	}

	// Commit transaction
	// if err := tx.Commit(); err != nil {
	// 	log.Fatalf("Failed to commit transaction: %v", err)
	// }

	log.Println("Data successfully copied from SQLite to PostgreSQL")
}
