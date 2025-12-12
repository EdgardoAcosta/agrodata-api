package database

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Config controls how the database connection is established.
type Config struct {
	Driver   string
	Source   string
	LogLevel logger.LogLevel
}

// Open creates a database connection using the configured driver.
func Open(cfg Config) (*gorm.DB, error) {
	var dialector gorm.Dialector

	switch strings.ToLower(cfg.Driver) {
	case "sqlite":
		if err := ensureSQLitePath(cfg.Source); err != nil {
			return nil, err
		}
		dialector = sqlite.Open(cfg.Source)
	default:
		return nil, fmt.Errorf("database driver %q not supported", cfg.Driver)
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(cfg.LogLevel),
	})
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}

	return db, nil
}

// Migrate runs automatic migrations for core domain models.
// Only migrates the User table, as other tables are managed via schema.sql
func Migrate(db *gorm.DB) error {
	// CMS and Warehouse tables are managed via schema.sql
	// Only auto-migrate tables not in schema.sql
	return nil
}

// ParseLogLevel converts human-readable log level strings into the gorm logger levels.
func ParseLogLevel(raw string) logger.LogLevel {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "silent":
		return logger.Silent
	case "error":
		return logger.Error
	case "info":
		return logger.Info
	default:
		return logger.Warn
	}
}

func ensureSQLitePath(source string) error {
	path := strings.TrimPrefix(source, "file:")
	if idx := strings.Index(path, "?"); idx > -1 {
		path = path[:idx]
	}
	dir := filepath.Dir(path)
	if dir == "." || dir == "" {
		return nil
	}
	return os.MkdirAll(dir, 0o755)
}
