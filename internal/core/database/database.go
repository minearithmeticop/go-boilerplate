package database

import (
	"context"

	"fmt"
	"time"

	_ "github.com/denisenkom/go-mssqldb"
	"github.com/jmoiron/sqlx"

	"microservice/internal/core/config"
)

// Database represents a database connection
type Database struct {
	DB *sqlx.DB
}

// New creates a new database connection
func New(cfg *config.Config) (*Database, error) {
	connStr := fmt.Sprintf("server=%s;port=%d;database=%s;user id=%s;password=%s;",
		cfg.DBServer, cfg.DBPort, cfg.DBName, cfg.DBUser, cfg.DBPassword)

	db, err := sqlx.Connect("sqlserver", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Configure connection pooling
	db.SetMaxOpenConns(cfg.DBMaxOpenConns)
	db.SetMaxIdleConns(cfg.DBMaxIdleConns)
	db.SetConnMaxLifetime(time.Duration(cfg.DBConnMaxLifetime) * time.Second)

	return &Database{DB: db}, nil
}

// Close closes the database connection
func (d *Database) Close() error {
	return d.DB.Close()
}

// Ping checks database connectivity
func (d *Database) Ping(ctx context.Context) error {
	return d.DB.PingContext(ctx)
}
