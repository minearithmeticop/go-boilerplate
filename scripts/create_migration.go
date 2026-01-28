package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	migrationNameArg := flag.String("name", "", "A descriptive name for the migration (e.g., create_users_table). Required.")
	migrationsDir := flag.String("dir", "migrations", "Directory to store migration files.")
	flag.Parse()

	if *migrationNameArg == "" {
		fmt.Println("Error: -name argument is required.")
		fmt.Println("Usage: go run scripts/create_migration.go -name <migration_name> [-dir <migrations_folder>]")
		os.Exit(1)
	}

	// Create migrations directory if it doesn't exist
	if _, err := os.Stat(*migrationsDir); os.IsNotExist(err) {
		if err := os.MkdirAll(*migrationsDir, 0755); err != nil {
			fmt.Printf("Error creating migrations directory %s: %v\n", *migrationsDir, err)
			os.Exit(1)
		}
	}

	// Generate migration filename with timestamp
	timestamp := time.Now().Format("20060102150405")
	// Sanitize the name: lowercase and replace spaces/hyphens with underscores
	safeMigrationName := strings.ReplaceAll(strings.ToLower(*migrationNameArg), " ", "_")
	safeMigrationName = strings.ReplaceAll(safeMigrationName, "-", "_")

	migrationFilename := fmt.Sprintf("%s_%s.sql", timestamp, safeMigrationName)
	migrationFilePath := filepath.Join(*migrationsDir, migrationFilename)

	// Content for the new migration file (can be customized)
	fileContent := []byte(fmt.Sprintf("-- Migration: %s\n-- Created at: %s\n\n-- Add your SQL DDL statements here\n\n",
		safeMigrationName,
		time.Now().Format(time.RFC3339)))

	// Write content to new migration file
	err := os.WriteFile(migrationFilePath, fileContent, 0644)
	if err != nil {
		fmt.Printf("Error writing migration file %s: %v\n", migrationFilePath, err)
		os.Exit(1)
	}

	fmt.Printf("Successfully created migration file: %s\n", migrationFilePath)
}
