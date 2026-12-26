package archive

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"lifetime/server/modules/monitors/model"
)

// RecordStore manages per-year SQLite databases (storage/<YYYY>.db) holding only monitor_checks & monitor_events.
type RecordStore struct {
	storageDir string
	mu         sync.RWMutex
	dbs        map[int]*gorm.DB
}

// NewRecordStore creates a yearly record store rooted at storageDir (e.g. "storage").
func NewRecordStore(storageDir string) *RecordStore {
	if storageDir == "" || storageDir == "." {
		storageDir = "storage"
	}
	return &RecordStore{
		storageDir: storageDir,
		dbs:        make(map[int]*gorm.DB),
	}
}

// StorageDir returns the directory holding database.db and <YYYY>.db files.
func (s *RecordStore) StorageDir() string {
	return s.storageDir
}

// ForTime returns the yearly record DB for t's UTC year.
func (s *RecordStore) ForTime(t time.Time) (*gorm.DB, error) {
	return s.ForYear(t.UTC().Year())
}

// ForYear opens (or returns cached) storage/<year>.db containing only monitor_checks and monitor_events.
func (s *RecordStore) ForYear(year int) (*gorm.DB, error) {
	if year < 1970 || year > 2100 {
		year = time.Now().UTC().Year()
	}

	s.mu.RLock()
	if db, ok := s.dbs[year]; ok {
		s.mu.RUnlock()
		return db, nil
	}
	s.mu.RUnlock()

	s.mu.Lock()
	defer s.mu.Unlock()
	if db, ok := s.dbs[year]; ok {
		return db, nil
	}

	if err := os.MkdirAll(s.storageDir, 0o750); err != nil {
		return nil, fmt.Errorf("create record storage dir: %w", err)
	}

	dbPath := filepath.Join(s.storageDir, fmt.Sprintf("%d.db", year))
	dsn := fmt.Sprintf(
		"file:%s?_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)&_pragma=cache_size(-16000)&_pragma=temp_store(MEMORY)&_pragma=mmap_size(67108864)&_pragma=wal_autocheckpoint(1000)",
		dbPath,
	)

	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default,
	})
	if err != nil {
		return nil, fmt.Errorf("open yearly record db %d: %w", year, err)
	}
	if sqlDB, err := db.DB(); err == nil {
		sqlDB.SetMaxOpenConns(1)
	}

	if db.Migrator().HasColumn(&model.MonitorCheck{}, "monitor_id") && !db.Migrator().HasColumn(&model.MonitorCheck{}, "server_id") {
		_ = db.Migrator().RenameColumn(&model.MonitorCheck{}, "monitor_id", "server_id")
	}
	if db.Migrator().HasColumn(&model.MonitorEvent{}, "monitor_id") && !db.Migrator().HasColumn(&model.MonitorEvent{}, "server_id") {
		_ = db.Migrator().RenameColumn(&model.MonitorEvent{}, "monitor_id", "server_id")
	}

	if err := db.AutoMigrate(&model.MonitorCheck{}, &model.MonitorEvent{}); err != nil {
		return nil, fmt.Errorf("migrate yearly record db %d: %w", year, err)
	}

	s.dbs[year] = db
	return db, nil
}

// YearExists reports whether storage/<year>.db exists on disk (or is the current year).
func (s *RecordStore) YearExists(year int) bool {
	if year == time.Now().UTC().Year() {
		return true
	}
	_, err := os.Stat(filepath.Join(s.storageDir, fmt.Sprintf("%d.db", year)))
	return err == nil
}

// ListAvailableYears returns available years sorted descending (always including current year).
func (s *RecordStore) ListAvailableYears() []int {
	current := time.Now().UTC().Year()
	seen := map[int]bool{current: true}

	entries, err := os.ReadDir(s.storageDir)
	if err == nil {
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".db") {
				continue
			}
			stem := strings.TrimSuffix(e.Name(), ".db")
			if y, convErr := strconv.Atoi(stem); convErr == nil && y >= 2000 && y <= 2100 {
				seen[y] = true
			}
		}
	}

	years := make([]int, 0, len(seen))
	for y := range seen {
		years = append(years, y)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(years)))
	return years
}

// CheckpointAll flushes WAL frames for all open yearly databases (safe before backup downloads).
func (s *RecordStore) CheckpointAll() {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, db := range s.dbs {
		db.Exec("PRAGMA wal_checkpoint(PASSIVE);")
	}
}

// CloseAll checkpoints WAL and closes all open yearly record connections.
func (s *RecordStore) CloseAll() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for y, db := range s.dbs {
		db.Exec("PRAGMA wal_checkpoint(TRUNCATE);")
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
		delete(s.dbs, y)
	}
}
