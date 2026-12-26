package archive

import (
	"path/filepath"
	"testing"

	"lifetime/server/modules/monitors/model"
)

func TestRecordStoreCreatesYearlyDBWithOnlyRecordTables(t *testing.T) {
	dir := t.TempDir()
	store := NewRecordStore(dir)
	defer store.CloseAll()

	db, err := store.ForYear(2026)
	if err != nil {
		t.Fatalf("ForYear(2026) failed: %v", err)
	}

	if !db.Migrator().HasTable(&model.MonitorCheck{}) {
		t.Fatalf("expected monitor_checks table in 2026.db")
	}
	if !db.Migrator().HasTable(&model.MonitorEvent{}) {
		t.Fatalf("expected monitor_events table in 2026.db")
	}
	if db.Migrator().HasTable(&model.Monitor{}) {
		t.Fatalf("monitors table must NOT exist in 2026.db")
	}
	if db.Migrator().HasTable(&model.ServerGroup{}) {
		t.Fatalf("server_groups table must NOT exist in 2026.db")
	}

	if _, err := filepath.Abs(filepath.Join(dir, "2026.db")); err != nil {
		t.Fatal(err)
	}

	years := store.ListAvailableYears()
	found := false
	for _, y := range years {
		if y == 2026 {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected 2026 in ListAvailableYears(), got %v", years)
	}
}
