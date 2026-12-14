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

	for _, table := range []string{"sessions", "ingredients", "tags", "recipes", "recipe_ingredients", "recipe_tags", "photos"} {
		var exists bool
		err := pool.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM information_schema.tables
			 WHERE table_schema = current_schema() AND table_name = $1)`, table).Scan(&exists)
		if err != nil {
			t.Fatal(err)
		}
		if !exists {
			t.Errorf("table %s missing", table)
		}
	}
}

// The constraints of 002_recipes.sql reject what the API must never store.
func TestRecipeConstraints(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	if err := migrate.Up(ctx, pool, migrations.FS); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	setup := []string{
		`INSERT INTO ingredients (id, name, name_key) VALUES (1, 'Oignon', 'oignon')`,
		`INSERT INTO recipes (id, title, title_key, servings) VALUES (1, 'Curry', 'curry', 4)`,
		`INSERT INTO recipe_ingredients (recipe_id, position, ingredient_id, quantity, unit) VALUES (1, 0, 1, 2, 'piece')`,
		`INSERT INTO recipe_ingredients (recipe_id, position, ingredient_id) VALUES (1, 1, 1)`,
	}
	for _, q := range setup {
		if _, err := pool.Exec(ctx, q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}

	rejected := []struct {
		name  string
		query string
	}{
		{"duplicate ingredient key", `INSERT INTO ingredients (name, name_key) VALUES ('oignon', 'oignon')`},
		{"duplicate title key", `INSERT INTO recipes (title, title_key, servings) VALUES ('curry', 'curry', 2)`},
		{"0 servings", `INSERT INTO recipes (title, title_key, servings) VALUES ('A', 'a', 0)`},
		{"51 servings", `INSERT INTO recipes (title, title_key, servings) VALUES ('B', 'b', 51)`},
		{"unknown unit", `INSERT INTO recipe_ingredients (recipe_id, position, ingredient_id, quantity, unit) VALUES (1, 2, 1, 1, 'cup')`},
		{"unit without quantity", `INSERT INTO recipe_ingredients (recipe_id, position, ingredient_id, unit) VALUES (1, 2, 1, 'g')`},
		{"quantity without unit", `INSERT INTO recipe_ingredients (recipe_id, position, ingredient_id, quantity) VALUES (1, 2, 1, 3)`},
		{"zero quantity", `INSERT INTO recipe_ingredients (recipe_id, position, ingredient_id, quantity, unit) VALUES (1, 2, 1, 0, 'g')`},
		{"delete a used ingredient", `DELETE FROM ingredients WHERE id = 1`},
	}
	for _, tt := range rejected {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := pool.Exec(ctx, tt.query); err == nil {
				t.Errorf("%s: accepted, want a constraint violation", tt.query)
			}
		})
	}

	// Deleting a recipe removes its lines, which frees the ingredient.
	if _, err := pool.Exec(ctx, `DELETE FROM recipes WHERE id = 1`); err != nil {
		t.Fatalf("delete recipe: %v", err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM ingredients WHERE id = 1`); err != nil {
		t.Errorf("delete a freed ingredient: %v", err)
	}
}
