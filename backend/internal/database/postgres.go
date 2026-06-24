package database

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var DB *pgxpool.Pool

func InitPostgres() {
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		connStr = "postgres://copilot_user:copilot_password@localhost:5435/copilot_records?sslmode=disable"
	}

	config, err := pgxpool.ParseConfig(connStr)
	if err != nil {
		log.Fatalf("Unable to parse database URL: %v", err)
	}

	config.MaxConns = 10
	config.MinConns = 2
	config.MaxConnIdleTime = 30 * time.Minute

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("Database ping failed: %v", err)
	}

	log.Println("✅ Successfully connected to Postgres on port 5435!")
	DB = pool
}

func EnsureTables() {
	query := `
	CREATE TABLE IF NOT EXISTS patient_analyses (
		id SERIAL PRIMARY KEY,
		file_path TEXT NOT NULL,
		vitals TEXT NOT NULL,
		suggestions TEXT NOT NULL,
		citations TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`
	
	_, err := DB.Exec(context.Background(), query)
	if err != nil {
		log.Fatalf("Failed to create tables: %v", err)
	}
}

func SaveAnalysis(filePath, vitals, suggestions, citations string) error {
	query := `
	INSERT INTO patient_analyses (file_path, vitals, suggestions, citations)
	VALUES ($1, $2, $3, $4)`
	
	_, err := DB.Exec(context.Background(), query, filePath, vitals, suggestions, citations)
	return err
}