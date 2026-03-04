package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/go-jet/jet/v2/generator/metadata"
	"github.com/go-jet/jet/v2/generator/sqlite"
	"github.com/go-jet/jet/v2/generator/template"
	sqlitedialect "github.com/go-jet/jet/v2/sqlite"
	_ "github.com/ncruces/go-sqlite3/driver"
	_ "github.com/ncruces/go-sqlite3/embed"
)

func main() {
	var (
		dbPath     = flag.String("db", "./kraito.db", "SQLite database file path")
		destPath   = flag.String("path", "./internal/gen/jet", "Destination path for generated files")
		schemaName = flag.String("schema", "kraito", "Output schema/package name")
	)
	flag.Parse()

	if _, err := os.Stat(*dbPath); os.IsNotExist(err) {
		log.Fatalf("Database file not found: %s\nRun 'sqlite3def %s < schema/kraito.ddl' first.", *dbPath, *dbPath)
	}

	db, err := sql.Open("sqlite3", "file:"+*dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	outputSchema := *schemaName
	tmpl := template.Default(sqlitedialect.Dialect).
		UseSchema(func(schema metadata.Schema) template.Schema {
			return template.DefaultSchema(schema).
				UsePath(outputSchema)
		})

	if err := sqlite.GenerateDB(db, *destPath, tmpl); err != nil {
		log.Fatalf("Failed to generate jet code: %v", err)
	}

	fmt.Printf("Successfully generated jet code in %s/%s\n", *destPath, outputSchema)
}
