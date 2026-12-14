package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"zazi.cool/menus/internal/dbtest"
	"zazi.cool/menus/internal/migrate"
	"zazi.cool/menus/internal/recipe"
	"zazi.cool/menus/internal/store"
	"zazi.cool/menus/migrations"
)

// fakeRecipes answers every recipe route with one fixed recipe: enough for the golden
// files and the routes that never reach the store.
type fakeRecipes struct {
	rec recipe.Recipe
}

func (f *fakeRecipes) ListRecipes(context.Context) ([]recipe.Summary, error) {
	return []recipe.Summary{f.rec.Summary, {ID: 2, Title: "Gratin dauphinois", Servings: 6}}, nil
}

func (f *fakeRecipes) GetRecipe(_ context.Context, id int64) (recipe.Recipe, error) {
	if id != f.rec.ID {
		return recipe.Recipe{}, recipe.ErrNotFound
	}
	return f.rec, nil
}

func (f *fakeRecipes) CreateRecipe(context.Context, recipe.Input) (recipe.Recipe, error) {
	return f.rec, nil
}

func (f *fakeRecipes) UpdateRecipe(_ context.Context, id int64, _ recipe.Input) (recipe.Recipe, error) {
	return f.GetRecipe(context.Background(), id)
}

func (f *fakeRecipes) DeleteRecipe(context.Context, int64) error { return nil }

func ptr[T any](v T) *T { return &v }

// curry is the recipe of the golden files: every kind of line and of macro.
func curry() recipe.Recipe {
	return recipe.Recipe{
		Summary: recipe.Summary{ID: 1, Title: "Curry de lentilles", Servings: 4, Tags: []string{"rapide", "végé"}},
		Ingredients: []recipe.Line{
			{IngredientID: 1, Name: "lentilles corail", Quantity: ptr(200.0), Unit: ptr(recipe.Gram)},
			{IngredientID: 2, Name: "oignon", Quantity: ptr(1.0), Unit: ptr(recipe.Piece), Note: "émincé"},
			{IngredientID: 3, Name: "curry", Pantry: true, Quantity: ptr(1.0), Unit: ptr(recipe.Tablespoon)},
			{IngredientID: 4, Name: "sel", Pantry: true},
		},
		Steps:  []string{"Rincer les lentilles.", "Faire revenir l'oignon."},
		Macros: recipe.Macros{Kcal: ptr(450.0), Protein: ptr(22.5)},
	}
}

func fakeRecipesHandler() http.Handler {
	cfg := testConfig()
	cfg.Store = fakeStore{fakeRecipes: &fakeRecipes{rec: curry()}}
	return NewHandler(cfg)
}

// dbHandler serves the API on a real store over a fresh, migrated schema (skipped
// without TEST_DATABASE_URL), and returns the store to seed ingredients.
func dbHandler(t *testing.T) (http.Handler, *store.Store) {
	h, st, _ := dbHandlerWithPool(t)
	return h, st
}

// dbHandlerWithPool is dbHandler, plus the pool to look at the tables directly.
func dbHandlerWithPool(t *testing.T) (http.Handler, *store.Store, *pgxpool.Pool) {
	t.Helper()
	pool := dbtest.New(t)
	if err := migrate.Up(context.Background(), pool, migrations.FS); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	st := store.New(pool)
	cfg := testConfig()
	cfg.Store = st
	return NewHandler(cfg), st, pool
}

func seedIngredient(t *testing.T, st *store.Store, name string, pantry bool) int64 {
	t.Helper()
	in, err := st.CreateIngredient(context.Background(), name, pantry)
	if err != nil {
		t.Fatal(err)
	}
	return in.ID
}

func decodeRecipe(t *testing.T, body []byte) recipeJSON {
	t.Helper()
	var rec recipeJSON
	if err := json.Unmarshal(body, &rec); err != nil {
		t.Fatalf("decode %q: %v", body, err)
	}
	return rec
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// curryInput is the « Curry de lentilles » of CA1, on the given ingredient ids.
func curryInput(lentilles, oignon, curryID int64) recipeInputJSON {
	return recipeInputJSON{
		Title: "Curry de lentilles", Servings: 4, Tags: []string{"végé", "rapide"},
		Ingredients: []recipeLineInputJSON{
			{IngredientID: lentilles, Quantity: ptr(200.0), Unit: ptr(recipe.Gram)},
			{IngredientID: oignon, Quantity: ptr(1.0), Unit: ptr(recipe.Piece), Note: "émincé"},
			{IngredientID: curryID, Quantity: ptr(1.0), Unit: ptr(recipe.Tablespoon)},
		},
		Steps: []string{"Rincer les lentilles.", "Faire revenir l'oignon.", "Ajouter le curry."},
	}
}

func seedCurry(t *testing.T, h http.Handler, st *store.Store) recipeJSON {
	t.Helper()
	lentilles := seedIngredient(t, st, "lentilles corail", false)
	oignon := seedIngredient(t, st, "oignon", false)
	curryID := seedIngredient(t, st, "curry", true)
	rec := apiRequest(h, http.MethodPost, "/api/recipes", mustJSON(t, curryInput(lentilles, oignon, curryID)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create = %d %s", rec.Code, rec.Body.String())
	}
	return decodeRecipe(t, rec.Body.Bytes())
}

// CA1: a recipe created then read back is identical, note included; the same title up
// to case is refused.
func TestCA1CreateAndReadRecipe(t *testing.T) {
	h, st := dbHandler(t)
	created := seedCurry(t, h, st)

	rec := apiRequest(h, http.MethodGet, fmt.Sprintf("/api/recipes/%d", created.ID), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get = %d %s", rec.Code, rec.Body.String())
	}
	got := decodeRecipe(t, rec.Body.Bytes())
	if got.Title != "Curry de lentilles" || got.Servings != 4 || got.ShownServings != 4 ||
		!slices.Equal(got.Tags, []string{"rapide", "végé"}) || len(got.Steps) != 3 || got.PhotoID != nil {
		t.Errorf("recipe = %+v", got)
	}
	var lines []string
	for _, l := range got.Ingredients {
		lines = append(lines, fmt.Sprintf("%s|%s|%s|%v", l.Name, l.Display, l.Note, l.Pantry))
	}
	want := []string{"lentilles corail|200 g||false", "oignon|1 pièce|émincé|false", "curry|1 c. à soupe||true"}
	if !slices.Equal(lines, want) {
		t.Errorf("lines = %q, want %q", lines, want)
	}

	dup := curryInput(got.Ingredients[0].IngredientID, got.Ingredients[1].IngredientID, got.Ingredients[2].IngredientID)
	dup.Title = "curry de LENTILLES"
	rec = apiRequest(h, http.MethodPost, "/api/recipes", mustJSON(t, dup))
	if rec.Code != http.StatusConflict || errorCode(t, rec) != "title_taken" {
		t.Errorf("duplicate title = %d %s, want 409 title_taken", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "Une recette porte déjà ce titre. Choisis-en un autre.") {
		t.Errorf("message = %s", rec.Body.String())
	}
}

// CA2: a line added, two steps swapped and a tag removed are all saved; the tag no
// recipe uses any more is gone.
func TestCA2EditRecipe(t *testing.T) {
	h, st, pool := dbHandlerWithPool(t)
	created := seedCurry(t, h, st)
	coco := seedIngredient(t, st, "lait de coco", false)

	in := curryInput(created.Ingredients[0].IngredientID, created.Ingredients[1].IngredientID, created.Ingredients[2].IngredientID)
	in.Ingredients = append(in.Ingredients, recipeLineInputJSON{IngredientID: coco, Quantity: ptr(40.0), Unit: ptr(recipe.Centiliter)})
	in.Steps[0], in.Steps[1] = in.Steps[1], in.Steps[0]
	in.Tags = []string{"végé"}
	path := fmt.Sprintf("/api/recipes/%d", created.ID)
	if rec := apiRequest(h, http.MethodPut, path, mustJSON(t, in)); rec.Code != http.StatusOK {
		t.Fatalf("put = %d %s", rec.Code, rec.Body.String())
	}

	got := decodeRecipe(t, apiRequest(h, http.MethodGet, path, "").Body.Bytes())
	if len(got.Ingredients) != 4 || got.Ingredients[3].Display != "40 cl" ||
		got.Steps[0] != "Faire revenir l'oignon." || got.Steps[1] != "Rincer les lentilles." ||
		!slices.Equal(got.Tags, []string{"végé"}) {
		t.Errorf("after edit = %+v", got)
	}
	list := apiRequest(h, http.MethodGet, "/api/recipes", "").Body.String()
	if strings.Contains(list, "rapide") {
		t.Errorf("list still has the removed tag: %s", list)
	}
	var tags []string
	if err := pool.QueryRow(context.Background(), `SELECT array_agg(name ORDER BY name) FROM tags`).Scan(&tags); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(tags, []string{"végé"}) {
		t.Errorf("tags table = %q, want [végé]", tags)
	}
}

// CA8: the recipe shown for 6 servings is scaled and rounded; the stored servings and
// quantities do not change.
func TestCA8ScaledRecipe(t *testing.T) {
	h, st := dbHandler(t)
	created := seedCurry(t, h, st)
	path := fmt.Sprintf("/api/recipes/%d", created.ID)

	rec := apiRequest(h, http.MethodGet, path+"?servings=6", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get = %d %s", rec.Code, rec.Body.String())
	}
	got := decodeRecipe(t, rec.Body.Bytes())
	var displays []string
	for _, l := range got.Ingredients {
		displays = append(displays, l.Display)
	}
	if want := []string{"300 g", "2 pièces", "1,5 c. à soupe"}; !slices.Equal(displays, want) {
		t.Errorf("displays = %q, want %q", displays, want)
	}
	if got.Servings != 4 || got.ShownServings != 6 || *got.Ingredients[0].Quantity != 200 {
		t.Errorf("servings = %d, shown = %d, quantity = %v", got.Servings, got.ShownServings, *got.Ingredients[0].Quantity)
	}
	if again := decodeRecipe(t, apiRequest(h, http.MethodGet, path, "").Body.Bytes()); again.ShownServings != 4 {
		t.Errorf("stored recipe changed: %+v", again)
	}

	for _, q := range []string{"0", "51", "abc", "2.5"} {
		rec := apiRequest(h, http.MethodGet, path+"?servings="+q, "")
		if rec.Code != http.StatusUnprocessableEntity || errorCode(t, rec) != "invalid_servings" {
			t.Errorf("?servings=%s = %d %s, want 422", q, rec.Code, rec.Body.String())
		}
	}
}

func TestDeleteRecipe(t *testing.T) {
	h, st := dbHandler(t)
	created := seedCurry(t, h, st)
	path := fmt.Sprintf("/api/recipes/%d", created.ID)
	if rec := apiRequest(h, http.MethodDelete, path, ""); rec.Code != http.StatusNoContent {
		t.Errorf("delete = %d %s", rec.Code, rec.Body.String())
	}
	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		if rec := apiRequest(h, method, path, ""); rec.Code != http.StatusNotFound {
			t.Errorf("%s after delete = %d, want 404", method, rec.Code)
		}
	}
	if rec := apiRequest(h, http.MethodPut, path, `{"title":"X","servings":1}`); rec.Code != http.StatusNotFound {
		t.Errorf("put after delete = %d, want 404", rec.Code)
	}
	if list := apiRequest(h, http.MethodGet, "/api/recipes", ""); strings.TrimSpace(list.Body.String()) != "[]" {
		t.Errorf("list = %s, want []", list.Body.String())
	}
}

// An ingredient deleted meanwhile (or never created) is a validation error, not a 500.
func TestRecipeWithUnknownIngredient(t *testing.T) {
	h, _ := dbHandler(t)
	body := `{"title":"Fantôme","servings":2,"ingredients":[{"ingredientId":999,"quantity":null,"unit":null,"note":""}]}`
	rec := apiRequest(h, http.MethodPost, "/api/recipes", body)
	if rec.Code != http.StatusUnprocessableEntity || errorCode(t, rec) != "invalid_recipe" {
		t.Errorf("unknown ingredient = %d %s, want 422", rec.Code, rec.Body.String())
	}
}

// NF4: a long recipe (40 steps of 2 000 characters) fits; a body over 256 KiB does not.
func TestRecipeBodyLimit(t *testing.T) {
	h := fakeRecipesHandler()
	in := recipeInputJSON{Title: "Long", Servings: 2, Steps: slices.Repeat([]string{strings.Repeat("a", 2000)}, 40)}
	body := mustJSON(t, in)
	if len(body) < 80000 || len(body) > maxBody*2 {
		t.Fatalf("body of %d bytes, want about 80 KB", len(body))
	}
	if rec := apiRequest(h, http.MethodPost, "/api/recipes", body); rec.Code != http.StatusCreated {
		t.Errorf("80 KB recipe = %d %s, want 201", rec.Code, rec.Body.String())
	}

	// A valid JSON body of exactly 256 KiB + 1 byte: spaces before the closing brace.
	const prefix = `{"title":"Long","servings":2`
	big := prefix + strings.Repeat(" ", maxRecipeBody+1-len(prefix)-1) + "}"
	for _, method := range []string{http.MethodPost, http.MethodPut} {
		path := "/api/recipes"
		if method == http.MethodPut {
			path += "/1"
		}
		rec := apiRequest(h, method, path, big)
		if rec.Code != http.StatusRequestEntityTooLarge || errorCode(t, rec) != "too_large" {
			t.Errorf("%s of 256 KiB + 1 = %d, want 413", method, rec.Code)
		}
	}
	// Other routes keep the 64 KiB limit.
	if rec := apiRequest(h, http.MethodPost, "/api/ingredients", `{"name":"a"`+strings.Repeat(" ", maxBody)+`}`); rec.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("ingredient over 64 KiB = %d, want 413", rec.Code)
	}
}

// The validation answers 422 invalid_recipe with a French message, before the store.
func TestRecipeValidationErrors(t *testing.T) {
	tests := []struct{ name, body string }{
		{"no title", `{"title":"","servings":4}`},
		{"no servings", `{"title":"Curry"}`},
		{"51 servings", `{"title":"Curry","servings":51}`},
		{"photo before T9", `{"title":"Curry","servings":4,"photoId":3}`},
		{"unit without quantity", `{"title":"Curry","servings":4,"ingredients":[{"ingredientId":1,"quantity":null,"unit":"g","note":""}]}`},
		{"unknown unit", `{"title":"Curry","servings":4,"ingredients":[{"ingredientId":1,"quantity":2,"unit":"cup","note":""}]}`},
		{"quantity with 4 decimals", `{"title":"Curry","servings":4,"ingredients":[{"ingredientId":1,"quantity":0.1234,"unit":"g","note":""}]}`},
		{"macro with 2 decimals", `{"title":"Curry","servings":4,"macros":{"kcal":1.25,"protein":null,"carbs":null,"fat":null}}`},
		{"empty step", `{"title":"Curry","servings":4,"steps":[""]}`},
	}
	h := fakeRecipesHandler()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, method := range []string{http.MethodPost, http.MethodPut} {
				path := "/api/recipes"
				if method == http.MethodPut {
					path += "/1"
				}
				rec := apiRequest(h, method, path, tt.body)
				if rec.Code != http.StatusUnprocessableEntity || errorCode(t, rec) != "invalid_recipe" {
					t.Errorf("%s = %d %s, want 422 invalid_recipe", method, rec.Code, rec.Body.String())
				}
			}
		})
	}
}

func TestRecipeNotFound(t *testing.T) {
	h := fakeRecipesHandler()
	for _, path := range []string{"/api/recipes/99", "/api/recipes/abc", "/api/recipes/0"} {
		if rec := apiRequest(h, http.MethodGet, path, ""); rec.Code != http.StatusNotFound || errorCode(t, rec) != "not_found" {
			t.Errorf("GET %s = %d %s, want 404", path, rec.Code, rec.Body.String())
		}
	}
}

func TestRecipeRoutesNeedSession(t *testing.T) {
	h := fakeRecipesHandler()
	for _, tt := range []struct{ method, path string }{
		{http.MethodGet, "/api/recipes"},
		{http.MethodGet, "/api/recipes/1"},
		{http.MethodPost, "/api/recipes"},
		{http.MethodPut, "/api/recipes/1"},
		{http.MethodDelete, "/api/recipes/1"},
	} {
		if rec := send(h, tt.method, tt.path, `{}`, nil); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s without session = %d, want 401", tt.method, tt.path, rec.Code)
		}
	}
}
