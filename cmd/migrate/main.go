package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"microservice/internal/core/config"
	"microservice/internal/core/database"
)

const (
	migrationsDir = "migrations"
)

func main() {
	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Connect to database
	db, err := database.New(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.DB.PingContext(ctx); err != nil {
		log.Fatalf("failed to ping database: %v", err)
	}
	log.Println("Successfully connected to the database.")

	files, err := os.ReadDir(migrationsDir) // Changed from ioutil.ReadDir
	if err != nil {
		log.Fatalf("failed to read migrations directory %s: %v", migrationsDir, err)
	}

	var migrationFiles []string
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".sql") {
			migrationFiles = append(migrationFiles, file.Name())
		}
	}

	sort.Slice(migrationFiles, func(i, j int) bool {
		return migrationFiles[i] < migrationFiles[j]
	})

	log.Printf("Found %d files in migrations directory. Attempting to apply all...\n", len(migrationFiles))

	for _, mf := range migrationFiles {
		fmt.Printf("Applying migration %s...\n", mf)
		filePath := filepath.Join(migrationsDir, mf)
		query, err := os.ReadFile(filePath) // Changed from ioutil.ReadFile
		if err != nil {
			log.Printf("WARNING: failed to read migration file %s: %v. Skipping this file.\n", mf, err)
			continue // Skip this file and try the next one
		}

		sqlScript := string(query)
		// For SQL Server, splitting by "GO" is crucial if scripts contain it.
		// A simple split by "\nGO\n" or "\r\nGO\r\n" might work for many cases.
		// For more robustness, a regex like `(?m)^GO$` could be used.
		batches := strings.Split(strings.ReplaceAll(sqlScript, "\r\n", "\n"), "\nGO\n")

		tx, err := db.DB.BeginTx(ctx, nil)
		if err != nil {
			log.Printf("WARNING: failed to begin transaction for migration file %s: %v. Skipping this file.\n", mf, err)
			continue // Skip this file
		}

		successInFile := true
		for i, batch := range batches {
			trimmedBatch := strings.TrimSpace(batch)
			log.Printf("Executing batch %d in migration file %s: \n%s\n", i+1, mf, trimmedBatch)
			if trimmedBatch == "" {
				continue
			}
			if _, err := tx.ExecContext(ctx, trimmedBatch); err != nil {
				// Log the error but don't necessarily stop all migrations.
				// The SQL script itself should handle "already exists" gracefully.
				// However, other errors might be critical.
				// For simplicity here, if any batch fails, we rollback this file's transaction.
				log.Printf("ERROR executing batch %d in migration file %s: %v. SQL: \n%s\n", i+1, mf, err, trimmedBatch)
				if rbErr := tx.Rollback(); rbErr != nil {
					log.Printf("ERROR: failed to rollback transaction for %s: %v\n", mf, rbErr)
				}
				successInFile = false
				break // Stop processing batches for this file
			}
		}

		if successInFile {
			if err := tx.Commit(); err != nil {
				log.Printf("WARNING: failed to commit transaction for migration file %s: %v. The changes might not be applied.\n", mf, err)
			} else {
				log.Printf("Successfully applied SQLs from file: %s\n", mf)
			}
		} else {
			log.Printf("File %s was not fully applied due to errors.\n", mf)
		}
	}

	log.Println("Finished attempting to apply all migration files.")
}
