package database

import (
	"os"
	"testing"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestRegisteredMigrationsValid(t *testing.T) {
	migs := RegisteredMigrations()
	if len(migs) == 0 {
		t.Fatal("expected at least one registered migration")
	}

	seen := make(map[string]bool, len(migs))
	prev := ""
	for _, m := range migs {
		if m.Version == "" || m.Name == "" || m.Up == nil {
			t.Fatalf("invalid migration entry: %+v", m)
		}
		if seen[m.Version] {
			t.Fatalf("duplicate migration version %s", m.Version)
		}
		if prev != "" && m.Version <= prev {
			t.Fatalf("migrations not strictly ordered: %s <= %s", m.Version, prev)
		}
		seen[m.Version] = true
		prev = m.Version
	}
}

// TestFreshMySQLMigrationAndSeed runs end-to-end against an empty database when TAMENG_TEST_DB_DSN is provided.
func TestFreshMySQLMigrationAndSeed(t *testing.T) {
	dsn := os.Getenv("TAMENG_TEST_DB_DSN")
	if dsn == "" {
		t.Skip("TAMENG_TEST_DB_DSN not set; skipping live MySQL fresh-database test")
	}

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open test MySQL DB: %v", err)
	}

	applied, err := RunMigrations(db)
	if err != nil {
		t.Fatalf("RunMigrations failed: %v", err)
	}
	if applied != len(RegisteredMigrations()) {
		t.Fatalf("expected %d applied migrations on fresh DB, got %d", len(RegisteredMigrations()), applied)
	}

	// Second run must be completely idempotent (0 applied).
	secondApplied, err := RunMigrations(db)
	if err != nil {
		t.Fatalf("second RunMigrations failed: %v", err)
	}
	if secondApplied != 0 {
		t.Fatalf("expected 0 migrations on second run, got %d", secondApplied)
	}

	if err := SeedDefaults(db, SeedOptions{SkipDockerInspect: true}); err != nil {
		t.Fatalf("SeedDefaults failed: %v", err)
	}
	// Idempotent re-seed must also succeed.
	if err := SeedDefaults(db, SeedOptions{SkipDockerInspect: true}); err != nil {
		t.Fatalf("second SeedDefaults failed: %v", err)
	}

	var rolesCnt, profilesCnt, enginesCnt, usersCnt int64
	db.Table("roles").Count(&rolesCnt)
	db.Table("scan_profiles").Count(&profilesCnt)
	db.Table("security_engines").Count(&enginesCnt)
	db.Table("users").Count(&usersCnt)
	if rolesCnt != 6 || profilesCnt != 6 || enginesCnt != 20 || usersCnt != 2 {
		t.Fatalf("unexpected seeded counts roles=%d profiles=%d engines=%d users=%d", rolesCnt, profilesCnt, enginesCnt, usersCnt)
	}
}
