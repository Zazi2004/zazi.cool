package store

import (
	"context"
	"errors"
	"slices"
	"testing"

	"zazi.cool/menus/internal/recipe"
)

func ptr[T any](v T) *T { return &v }

// mustValid validates an input the test knows to be valid.
func mustValid(t *testing.T, in recipe.Input) recipe.Input {
	t.Helper()
	out, err := in.Validate()
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	return out
}

func tagNames(t *testing.T, s *Store) []string {
	t.Helper()
	rows, err := s.pool.Query(context.Background(), `SELECT name FROM tags ORDER BY name_key`)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatal(err)
		}
		names = append(names, n)
	}
	return names
}

func TestCreateAndGetRecipe(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	lentilles := mustCreate(t, s, "lentilles corail", false)
	oignon := mustCreate(t, s, "oignon", false)

	created, err := s.CreateRecipe(ctx, mustValid(t, recipe.Input{
		Title: "Curry de lentilles", Servings: 4, Tags: []string{"végé", "Rapide"},
		Ingredients: []recipe.LineInput{
			{IngredientID: lentilles.ID, Quantity: ptr(0.125), Unit: ptr(recipe.Kilogram)},
			{IngredientID: oignon.ID, Note: "émincé"},
		},
		Steps:  []string{"Rincer.", "Cuire."},
		Macros: recipe.Macros{Kcal: ptr(450.0), Fat: ptr(12.5)},
	}))
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.GetRecipe(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Curry de lentilles" || got.Servings != 4 || !slices.Equal(got.Tags, []string{"Rapide", "végé"}) ||
		!slices.Equal(got.Steps, []string{"Rincer.", "Cuire."}) {
		t.Errorf("recipe = %+v", got)
	}
	m := got.Macros
	if m.Kcal == nil || *m.Kcal != 450 || m.Fat == nil || *m.Fat != 12.5 || m.Protein != nil || m.Carbs != nil {
		t.Errorf("macros = %+v", m)
	}
	if len(got.Ingredients) != 2 {
		t.Fatalf("lines = %+v", got.Ingredients)
	}
	l0, l1 := got.Ingredients[0], got.Ingredients[1]
	if l0.Name != "lentilles corail" || l0.Quantity == nil || *l0.Quantity != 0.125 || l0.Unit == nil || *l0.Unit != recipe.Kilogram {
		t.Errorf("line 0 = %+v", l0)
	}
	if l1.Name != "oignon" || l1.Quantity != nil || l1.Unit != nil || l1.Note != "émincé" {
		t.Errorf("line 1 = %+v", l1)
	}

	// Same title up to case and accents.
	_, err = s.CreateRecipe(ctx, mustValid(t, recipe.Input{Title: "CURRY DE LÉNTILLES", Servings: 2}))
	if !errors.Is(err, recipe.ErrTitleTaken) {
		t.Errorf("duplicate title: %v, want ErrTitleTaken", err)
	}

	if _, err := s.GetRecipe(ctx, created.ID+100); !errors.Is(err, recipe.ErrNotFound) {
		t.Errorf("unknown recipe: %v, want ErrNotFound", err)
	}
}

func TestCreateRecipeWithUnknownIngredient(t *testing.T) {
	s := newTestStore(t)
	_, err := s.CreateRecipe(context.Background(), mustValid(t, recipe.Input{
		Title: "Fantôme", Servings: 1, Tags: []string{"seul"},
		Ingredients: []recipe.LineInput{{IngredientID: 999}},
	}))
	var ve *recipe.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("err = %v, want a ValidationError", err)
	}
	// The transaction was rolled back: neither the recipe nor its tag exist.
	list, _ := s.ListRecipes(context.Background())
	if len(list) != 0 || len(tagNames(t, s)) != 0 {
		t.Errorf("recipes = %+v, tags = %q; want none", list, tagNames(t, s))
	}
}

func TestUpdateRecipeReplacesEverything(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	a := mustCreate(t, s, "ail", false)
	b := mustCreate(t, s, "beurre", false)
	rec, err := s.CreateRecipe(ctx, mustValid(t, recipe.Input{
		Title: "Pâtes", Servings: 2, Tags: []string{"rapide", "soir"},
		Ingredients: []recipe.LineInput{{IngredientID: a.ID}},
		Steps:       []string{"Un.", "Deux."},
	}))
	if err != nil {
		t.Fatal(err)
	}

	got, err := s.UpdateRecipe(ctx, rec.ID, mustValid(t, recipe.Input{
		Title: "Pâtes à l'ail", Servings: 3, Tags: []string{"Soir"},
		Ingredients: []recipe.LineInput{{IngredientID: b.ID}, {IngredientID: a.ID, Note: "pressé"}},
		Steps:       []string{"Deux.", "Un."},
	}))
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Pâtes à l'ail" || got.Servings != 3 || !slices.Equal(got.Steps, []string{"Deux.", "Un."}) ||
		len(got.Ingredients) != 2 || got.Ingredients[0].Name != "beurre" || got.Ingredients[1].Note != "pressé" {
		t.Errorf("updated = %+v", got)
	}
	// « Soir » is the existing tag « soir » (kept spelling); « rapide » is unused, so gone.
	if !slices.Equal(got.Tags, []string{"soir"}) || !slices.Equal(tagNames(t, s), []string{"soir"}) {
		t.Errorf("tags = %q, table = %q; want [soir]", got.Tags, tagNames(t, s))
	}

	if _, err := s.UpdateRecipe(ctx, rec.ID+100, mustValid(t, recipe.Input{Title: "X", Servings: 1})); !errors.Is(err, recipe.ErrNotFound) {
		t.Errorf("unknown recipe: %v, want ErrNotFound", err)
	}
	other, err := s.CreateRecipe(ctx, mustValid(t, recipe.Input{Title: "Gratin", Servings: 2}))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateRecipe(ctx, other.ID, mustValid(t, recipe.Input{Title: "pates a l'AIL", Servings: 2})); !errors.Is(err, recipe.ErrTitleTaken) {
		t.Errorf("title of another recipe: %v, want ErrTitleTaken", err)
	}
	// Changing only the case of its own title is allowed.
	if _, err := s.UpdateRecipe(ctx, other.ID, mustValid(t, recipe.Input{Title: "GRATIN", Servings: 2})); err != nil {
		t.Errorf("same key, same recipe: %v", err)
	}
}

func TestListAndDeleteRecipes(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	if list, err := s.ListRecipes(ctx); err != nil || len(list) != 0 {
		t.Fatalf("empty list = %v, %v", list, err)
	}
	for _, in := range []recipe.Input{
		{Title: "Œufs brouillés", Servings: 1, Tags: []string{"rapide", "Brunch"}},
		{Title: "Endives", Servings: 2},
		{Title: "Zucchini", Servings: 2, Tags: []string{"rapide"}},
	} {
		if _, err := s.CreateRecipe(ctx, mustValid(t, in)); err != nil {
			t.Fatal(err)
		}
	}
	list, err := s.ListRecipes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var titles []string
	for _, r := range list {
		titles = append(titles, r.Title)
	}
	if !slices.Equal(titles, []string{"Endives", "Œufs brouillés", "Zucchini"}) {
		t.Errorf("titles = %q, want sorted by key", titles)
	}
	if !slices.Equal(list[1].Tags, []string{"Brunch", "rapide"}) || list[0].Tags == nil || len(list[0].Tags) != 0 {
		t.Errorf("tags = %q / %#v", list[1].Tags, list[0].Tags)
	}

	if err := s.DeleteRecipe(ctx, list[1].ID); err != nil {
		t.Fatal(err)
	}
	if got := tagNames(t, s); !slices.Equal(got, []string{"rapide"}) {
		t.Errorf("tags after delete = %q, want [rapide] (Brunch orphaned)", got)
	}
	if err := s.DeleteRecipe(ctx, list[1].ID); !errors.Is(err, recipe.ErrNotFound) {
		t.Errorf("second delete: %v, want ErrNotFound", err)
	}
}
