package store

import (
	"context"
	"errors"
	"testing"

	"zazi.cool/menus/internal/dbtest"
	"zazi.cool/menus/internal/migrate"
	"zazi.cool/menus/internal/recipe"
	"zazi.cool/menus/migrations"
)

// newTestStore returns a store on a fresh, migrated schema.
func newTestStore(t *testing.T) *Store {
	t.Helper()
	pool := dbtest.New(t)
	if err := migrate.Up(context.Background(), pool, migrations.FS); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return New(pool)
}

func mustCreate(t *testing.T, s *Store, name string, pantry bool) recipe.Ingredient {
	t.Helper()
	in, err := s.CreateIngredient(context.Background(), name, pantry)
	if err != nil {
		t.Fatalf("create %q: %v", name, err)
	}
	return in
}

// useInRecipe inserts a recipe (directly in SQL: the recipe API comes in T5) whose
// lines use the given ingredients.
func useInRecipe(t *testing.T, s *Store, title string, ingredientIDs ...int64) {
	t.Helper()
	ctx := context.Background()
	var recipeID int64
	err := s.pool.QueryRow(ctx,
		`INSERT INTO recipes (title, title_key, servings) VALUES ($1, $1, 4) RETURNING id`, title).Scan(&recipeID)
	if err != nil {
		t.Fatalf("insert recipe: %v", err)
	}
	for pos, id := range ingredientIDs {
		_, err := s.pool.Exec(ctx,
			`INSERT INTO recipe_ingredients (recipe_id, position, ingredient_id) VALUES ($1, $2, $3)`,
			recipeID, pos, id)
		if err != nil {
			t.Fatalf("insert line: %v", err)
		}
	}
}

func TestCreateIngredient(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	oignon := mustCreate(t, s, "oignon", false)
	if oignon.ID == 0 || oignon.Name != "oignon" || oignon.Pantry || oignon.UsedBy != 0 {
		t.Errorf("created = %+v", oignon)
	}
	if cumin := mustCreate(t, s, "Cumin", true); !cumin.Pantry {
		t.Errorf("Cumin pantry = false, want true")
	}

	// CA6: same key, other case → the existing ingredient comes back.
	got, err := s.CreateIngredient(ctx, "Oignon", true)
	if !errors.Is(err, recipe.ErrNameTaken) {
		t.Fatalf("duplicate: err = %v, want ErrNameTaken", err)
	}
	if got != oignon {
		t.Errorf("duplicate: existing = %+v, want %+v", got, oignon)
	}
}

func TestListIngredients(t *testing.T) {
	s := newTestStore(t)
	oeufs := mustCreate(t, s, "Œufs", false)
	mustCreate(t, s, "Échalote", false)
	cumin := mustCreate(t, s, "Cumin", true)
	oignon := mustCreate(t, s, "oignon", false)
	useInRecipe(t, s, "curry", cumin.ID, oignon.ID)
	useInRecipe(t, s, "dal", cumin.ID)
	// The same ingredient twice in one recipe counts once.
	useInRecipe(t, s, "omelette", oeufs.ID, oeufs.ID)

	list, err := s.ListIngredients(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		name   string
		usedBy int
	}{{"Cumin", 2}, {"Échalote", 0}, {"Œufs", 1}, {"oignon", 1}}
	if len(list) != len(want) {
		t.Fatalf("list = %+v, want %d ingredients", list, len(want))
	}
	for i, w := range want {
		if list[i].Name != w.name || list[i].UsedBy != w.usedBy {
			t.Errorf("list[%d] = %+v, want %s used by %d", i, list[i], w.name, w.usedBy)
		}
	}
}

func TestListIngredientsEmpty(t *testing.T) {
	s := newTestStore(t)
	list, err := s.ListIngredients(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 0 {
		t.Errorf("list = %+v, want empty", list)
	}
}

func TestUpdateIngredient(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	oignon := mustCreate(t, s, "oignon", false)
	ail := mustCreate(t, s, "Ail", false)
	useInRecipe(t, s, "curry", oignon.ID)

	name := func(v string) *string { return &v }
	yes := true

	// Same key, other case: allowed.
	got, err := s.UpdateIngredient(ctx, oignon.ID, recipe.IngredientPatch{Name: name("Oignon")})
	if err != nil {
		t.Fatalf("rename case: %v", err)
	}
	if got.Name != "Oignon" || got.Pantry || got.UsedBy != 1 {
		t.Errorf("after rename = %+v", got)
	}

	// Only pantry: the name stays.
	got, err = s.UpdateIngredient(ctx, oignon.ID, recipe.IngredientPatch{Pantry: &yes})
	if err != nil {
		t.Fatalf("pantry: %v", err)
	}
	if got.Name != "Oignon" || !got.Pantry {
		t.Errorf("after pantry = %+v", got)
	}

	// The key of another ingredient: refused.
	if _, err := s.UpdateIngredient(ctx, ail.ID, recipe.IngredientPatch{Name: name("OIGNON")}); !errors.Is(err, recipe.ErrNameTaken) {
		t.Errorf("rename to a taken name: err = %v, want ErrNameTaken", err)
	}
	if _, err := s.UpdateIngredient(ctx, 9999, recipe.IngredientPatch{Pantry: &yes}); !errors.Is(err, recipe.ErrNotFound) {
		t.Errorf("unknown id: err = %v, want ErrNotFound", err)
	}

	// Renaming changes the key: the old one is free again.
	if _, err := s.UpdateIngredient(ctx, ail.ID, recipe.IngredientPatch{Name: name("Gousses d'ail")}); err != nil {
		t.Fatalf("rename: %v", err)
	}
	mustCreate(t, s, "ail", false)
}

func TestDeleteIngredient(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	used := mustCreate(t, s, "Riz", false)
	unused := mustCreate(t, s, "Échalote", false)
	useInRecipe(t, s, "riz cantonais", used.ID)

	if err := s.DeleteIngredient(ctx, used.ID); !errors.Is(err, recipe.ErrInUse) {
		t.Errorf("delete used: err = %v, want ErrInUse", err)
	}
	if err := s.DeleteIngredient(ctx, unused.ID); err != nil {
		t.Errorf("delete unused: %v", err)
	}
	if err := s.DeleteIngredient(ctx, unused.ID); !errors.Is(err, recipe.ErrNotFound) {
		t.Errorf("delete twice: err = %v, want ErrNotFound", err)
	}
	list, err := s.ListIngredients(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != used.ID {
		t.Errorf("list after delete = %+v, want only Riz", list)
	}
}
