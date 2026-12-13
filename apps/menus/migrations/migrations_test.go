package migrations_test

import (
	"context"
	"testing"

	"zazi.cool/menus/internal/dbtest"
	"zazi.cool/menus/internal/migrate"
	"zazi.cool/menus/migrations"
)

// Every migration applies to an empty database, and applying them again is a no-op.
func TestMigrationsOnEmptyDatabase(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	if err := migrate.Up(ctx, pool, migrations.FS); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := migrate.Up(ctx, pool, migrations.FS); err != nil {
		t.Fatalf("migrate again: %v", err)
	}

	var exists bool
	err := pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM information_schema.tables
		 WHERE table_schema = current_schema() AND table_name = 'sessions')`).Scan(&exists)
	if err != nil {
		t.Fatal(err)
	}
	if !exists {
		t.Error("table sessions missing")
	}
}
