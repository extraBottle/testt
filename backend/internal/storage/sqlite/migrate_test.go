package sqlite

import (
	"os"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func TestMigrateAppliesInitialSchema(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	migrationPath := filepath.Join("..", "..", "..", "migrations", "001_initial_schema.sql")
	migration, err := os.ReadFile(migrationPath)
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	if err := Migrate(db, string(migration)); err != nil {
		t.Fatalf("migrate sqlite schema: %v", err)
	}

	requiredTables := []string{
		"users",
		"profiles",
		"apps",
		"user_app_layouts",
		"app_launches",
		"devices",
		"device_events",
		"home_cards",
		"routines",
		"routine_actions",
		"routine_runs",
		"senior_checkins",
		"emergency_events",
		"guardian_notifications",
		"media_contents",
		"recommendations",
		"ads",
		"ad_impressions",
	}
	for _, table := range requiredTables {
		var count int
		err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?", table).Scan(&count)
		if err != nil {
			t.Fatalf("query sqlite_master for %s: %v", table, err)
		}
		if count != 1 {
			t.Fatalf("expected table %s to exist", table)
		}
	}
}

func TestMigrateEnforcesForeignKeys(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	migrationPath := filepath.Join("..", "..", "..", "migrations", "001_initial_schema.sql")
	migration, err := os.ReadFile(migrationPath)
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	if err := Migrate(db, string(migration)); err != nil {
		t.Fatalf("migrate sqlite schema: %v", err)
	}

	_, err = db.Exec(`
		INSERT INTO guardian_notifications (
			id, profile_id, emergency_event_id, status, target, message, created_at
		) VALUES (
			'guardian-notification-test', 'missing-profile', NULL, 'guardian_notified_mock',
			'guardian_mock', 'missing profile should fail', '2026-05-11T16:00:00+09:00'
		)
	`)
	if err == nil {
		t.Fatalf("expected foreign key violation for missing profile")
	}
}
