package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"foundry/internal/config"
	"foundry/internal/database"

	"gorm.io/gorm"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config load failed: %v", err)
	}

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}

	if err := ensureMigrationsTable(db); err != nil {
		log.Fatalf("ensure migrations table failed: %v", err)
	}

	files, err := migrationFiles("migrations")
	if err != nil {
		log.Fatalf("list migrations failed: %v", err)
	}

	for _, file := range files {
		applied, err := isApplied(db, file)
		if err != nil {
			log.Fatalf("check migration failed: %v", err)
		}
		if applied {
			continue
		}

		path := filepath.Join("migrations", file)
		data, err := os.ReadFile(path)
		if err != nil {
			log.Fatalf("read migration failed: %v", err)
		}

		if err := applyMigration(db, file, string(data)); err != nil {
			log.Fatalf("apply migration %s failed: %v", file, err)
		}

		log.Printf("applied %s", file)
	}
}

func ensureMigrationsTable(db *gorm.DB) error {
	return db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version TEXT PRIMARY KEY,
		applied_at TIMESTAMP DEFAULT NOW()
	)`).Error
}

func isApplied(db *gorm.DB, version string) (bool, error) {
	var count int64
	if err := db.Raw("SELECT COUNT(1) FROM schema_migrations WHERE version = ?", version).Scan(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func applyMigration(db *gorm.DB, version, sql string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		clean := strings.TrimSpace(sql)
		if clean != "" {
			if err := tx.Exec(clean).Error; err != nil {
				return err
			}
		}
		return tx.Exec("INSERT INTO schema_migrations (version) VALUES (?)", version).Error
	})
}

func migrationFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	files := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasSuffix(name, ".sql") {
			files = append(files, name)
		}
	}

	sort.Strings(files)
	if len(files) == 0 {
		return nil, fmt.Errorf("no migrations found")
	}

	return files, nil
}
