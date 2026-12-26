package config

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"lifetime/server/modules/monitors"
	"lifetime/server/modules/notifications"
	"lifetime/server/modules/settings"
)

// NewDatabase opens a pure-Go SQLite connection with WAL pragmas, ensures storage/ exists, and runs migrations.
func NewDatabase(dbPath string) (*gorm.DB, error) {
	if dbPath == "" {
		dbPath = ":memory:"
	}
	if dbPath != ":memory:" && !strings.HasPrefix(dbPath, "file::memory:") {
		if dir := filepath.Dir(dbPath); dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o750); err != nil {
				return nil, fmt.Errorf("create sqlite storage dir: %w", err)
			}
		}
	}

	dsn := dbPath
	if !strings.Contains(dsn, "_pragma=") && dsn != ":memory:" && !strings.HasPrefix(dsn, "file::memory:") {
		dsn = fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(ON)", dbPath)
	}

	gormLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
			Colorful:                  true,
		},
	)
	logger.Default = gormLogger

	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		return nil, fmt.Errorf("open sqlite database: %w", err)
	}

	if sqlDB, err := db.DB(); err == nil {
		sqlDB.SetMaxOpenConns(1)
	}

	if err := monitors.Migrate(db); err != nil {
		return nil, fmt.Errorf("auto-migrate monitors: %w", err)
	}
	if err := notifications.Migrate(db); err != nil {
		return nil, fmt.Errorf("auto-migrate notifications: %w", err)
	}
	if err := settings.Migrate(db); err != nil {
		return nil, fmt.Errorf("auto-migrate settings: %w", err)
	}

	return db, nil
}
