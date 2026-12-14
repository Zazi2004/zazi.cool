package store

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"zazi.cool/menus/internal/recipe"
)

func mustRecipe(t *testing.T, s *Store, in recipe.Input) recipe.Recipe {
	t.Helper()
	rec, err := s.CreateRecipe(context.Background(), mustValid(t, in))
	if err != nil {
		t.Fatalf("create %q: %v", in.Title, err)
	}
	return rec
}

func mustList(t *testing.T, s *Store) recipe.ShoppingList {
	t.Helper()
	sel, err := s.Selection(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return recipe.BuildShoppingList(sel)
}

func itemLabels(items []recipe.ShoppingItem) []string {
	out := []string{}
	for _, it := range items {
		s := it.Name
		if it.Display != "" {
			s += " — " + it.Display
		}
		if !it.Checked {
			s = "[ ] " + s
		}
		out = append(out, s)
	}
	return out
}

// ca9Store holds the two recipes of CA9 and their ingredients.
type ca9Store struct {
	s                    *Store
	curry, riz           recipe.Recipe
	rizID, selID, currID int64
}

func newCA9Store(t *testing.T) ca9Store {
	t.Helper()
	s := newTestStore(t)
	lentilles := mustCreate(t, s, "Lentilles corail", false)
	oignon := mustCreate(t, s, "Oignon", false)
	curryIng := mustCreate(t, s, "Curry", true)
	riz := mustCreate(t, s, "Riz", false)
	sel := mustCreate(t, s, "Sel", true)
	curry := mustRecipe(t, s, recipe.Input{
		Title: "Curry de lentilles", Servings: 4,
		Ingredients: []recipe.LineInput{
			{IngredientID: lentilles.ID, Quantity: ptr(200.0), Unit: ptr(recipe.Gram)},
			{IngredientID: oignon.ID, Quantity: ptr(1.0), Unit: ptr(recipe.Piece), Note: "émincé"},
			{IngredientID: curryIng.ID, Quantity: ptr(1.0), Unit: ptr(recipe.Tablespoon)},
		},
	})
	cantonais := mustRecipe(t, s, recipe.Input{
		Title: "Riz cantonais", Servings: 2,
		Ingredients: []recipe.LineInput{
			{IngredientID: riz.ID, Quantity: ptr(150.0), Unit: ptr(recipe.Gram)},
			{IngredientID: oignon.ID, Quantity: ptr(1.0), Unit: ptr(recipe.Piece)},
			{IngredientID: sel.ID},
		},
	})
	return ca9Store{s: s, curry: curry, riz: cantonais, rizID: riz.ID, selID: sel.ID, currID: curryIng.ID}
}

func TestCA9SelectionFromDatabase(t *testing.T) {
	c := newCA9Store(t)
	ctx := context.Background()
	if err := c.s.SelectRecipe(ctx, c.curry.ID, ptr(4)); err != nil {
		t.Fatal(err)
	}
	// No servings: the recipe's own (2), then changed to 4.
	if err := c.s.SelectRecipe(ctx, c.riz.ID, nil); err != nil {
		t.Fatal(err)
	}
	if got := mustList(t, c.s).Recipes[1].Servings; got != 2 {
		t.Errorf("servings by default = %d, want the recipe's 2", got)
	}
	if err := c.s.SelectRecipe(ctx, c.riz.ID, ptr(4)); err != nil {
		t.Fatal(err)
	}

	list := mustList(t, c.s)
	if got, want := itemLabels(list.ToBuy), []string{"Lentilles corail — 200 g", "Oignon — 3 pièces", "Riz — 300 g"}; !slices.Equal(got, want) {
		t.Errorf("toBuy = %q, want %q", got, want)
	}
	if got, want := itemLabels(list.Pantry), []string{"[ ] Curry — 1 c. à soupe", "[ ] Sel"}; !slices.Equal(got, want) {
		t.Errorf("pantry = %q, want %q", got, want)
	}
	// Recipes keep the order in which they were added, even after a servings change.
	want := []recipe.SelectedRecipe{{RecipeID: c.curry.ID, Title: "Curry de lentilles", Servings: 4}, {RecipeID: c.riz.ID, Title: "Riz cantonais", Servings: 4}}
	if !slices.Equal(list.Recipes, want) {
		t.Errorf("recipes = %+v, want %+v", list.Recipes, want)
	}
}

func TestSelectUnknownRecipe(t *testing.T) {
	s := newTestStore(t)
	if err := s.SelectRecipe(context.Background(), 99, nil); !errors.Is(err, recipe.ErrNotFound) {
		t.Errorf("select unknown = %v, want ErrNotFound", err)
	}
	if err := s.UnselectRecipe(context.Background(), 99); !errors.Is(err, recipe.ErrNotFound) {
		t.Errorf("unselect unknown = %v, want ErrNotFound", err)
	}
}

// CA3: deleting a selected recipe removes it, and its items, from the list.
func TestCA3DeletedRecipeLeavesSelection(t *testing.T) {
	c := newCA9Store(t)
	ctx := context.Background()
	for _, id := range []int64{c.curry.ID, c.riz.ID} {
		if err := c.s.SelectRecipe(ctx, id, nil); err != nil {
			t.Fatal(err)
		}
	}
	if err := c.s.DeleteRecipe(ctx, c.riz.ID); err != nil {
		t.Fatal(err)
	}
	list := mustList(t, c.s)
	if len(list.Recipes) != 1 || list.Recipes[0].RecipeID != c.curry.ID {
		t.Errorf("recipes = %+v, want only the curry", list.Recipes)
	}
	if got, want := itemLabels(list.ToBuy), []string{"Lentilles corail — 200 g", "Oignon — 1 pièce"}; !slices.Equal(got, want) {
		t.Errorf("toBuy = %q, want %q", got, want)
	}
}

// Only choices that differ from the default are stored.
func TestSetChoice(t *testing.T) {
	c := newCA9Store(t)
	ctx := context.Background()
	if err := c.s.SelectRecipe(ctx, c.riz.ID, nil); err != nil {
		t.Fatal(err)
	}
	stored := func() map[int64]bool {
		t.Helper()
		sel, err := c.s.Selection(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return sel.Choices
	}

	for _, step := range []struct {
		id      int64
		checked bool
		want    map[int64]bool
	}{
		{c.rizID, false, map[int64]bool{c.rizID: false}},
		{c.selID, true, map[int64]bool{c.rizID: false, c.selID: true}},
		{c.selID, true, map[int64]bool{c.rizID: false, c.selID: true}}, // twice: same row
		{c.rizID, true, map[int64]bool{c.selID: true}},                 // back to the default
		{c.selID, false, map[int64]bool{}},
	} {
		if err := c.s.SetChoice(ctx, step.id, step.checked); err != nil {
			t.Fatal(err)
		}
		if got := stored(); fmt.Sprint(got) != fmt.Sprint(step.want) {
			t.Errorf("after %d=%v: stored = %v, want %v", step.id, step.checked, got, step.want)
		}
	}

	// The curry is not selected: its pantry ingredient is not in the list.
	if err := c.s.SetChoice(ctx, c.currID, true); !errors.Is(err, recipe.ErrNotFound) {
		t.Errorf("choice on an ingredient out of the list = %v, want ErrNotFound", err)
	}
	if err := c.s.SetChoice(ctx, 999, true); !errors.Is(err, recipe.ErrNotFound) {
		t.Errorf("choice on an unknown ingredient = %v, want ErrNotFound", err)
	}
}

func TestExtras(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	for i := range recipe.MaxExtras {
		if err := s.AddExtra(ctx, fmt.Sprintf("Article %d", i+1)); err != nil {
			t.Fatalf("extra %d: %v", i+1, err)
		}
	}
	if err := s.AddExtra(ctx, "Un de trop"); !errors.Is(err, recipe.ErrTooManyExtras) {
		t.Errorf("extra 51 = %v, want ErrTooManyExtras", err)
	}
	list := mustList(t, s)
	if len(list.Extras) != recipe.MaxExtras || list.Extras[0].Label != "Article 1" || list.Extras[49].Label != "Article 50" {
		t.Errorf("extras = %+v", list.Extras)
	}
	if err := s.DeleteExtra(ctx, list.Extras[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteExtra(ctx, list.Extras[0].ID); !errors.Is(err, recipe.ErrNotFound) {
		t.Errorf("delete twice = %v, want ErrNotFound", err)
	}
	if err := s.AddExtra(ctx, "Papier toilette"); err != nil {
		t.Errorf("extra after a deletion: %v", err)
	}
	if got := mustList(t, s).Extras; got[len(got)-1].Label != "Papier toilette" {
		t.Errorf("last extra = %+v, want the one just added", got[len(got)-1])
	}
}

func TestClearSelection(t *testing.T) {
	c := newCA9Store(t)
	ctx := context.Background()
	if err := c.s.SelectRecipe(ctx, c.riz.ID, nil); err != nil {
		t.Fatal(err)
	}
	if err := c.s.SetChoice(ctx, c.rizID, false); err != nil {
		t.Fatal(err)
	}
	if err := c.s.AddExtra(ctx, "Papier toilette"); err != nil {
		t.Fatal(err)
	}
	if err := c.s.ClearSelection(ctx); err != nil {
		t.Fatal(err)
	}
	sel, err := c.s.Selection(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(sel.Recipes)+len(sel.Lines)+len(sel.Choices)+len(sel.Extras) != 0 {
		t.Errorf("selection after clear = %+v", sel)
	}
	// Recipes and catalogue are untouched.
	if _, err := c.s.GetRecipe(ctx, c.riz.ID); err != nil {
		t.Errorf("recipe after clear: %v", err)
	}
}
