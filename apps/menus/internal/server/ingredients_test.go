package server

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"zazi.cool/menus/internal/recipe"
)

// fakeIngredients is an in-memory catalogue with the rules of the real store: unique
// key, usage counts set by the test, deletion refused while used.
type fakeIngredients struct {
	items  []recipe.Ingredient
	nextID int64
}

func newFakeIngredients(seed ...recipe.Ingredient) *fakeIngredients {
	f := &fakeIngredients{nextID: 1}
	for _, in := range seed {
		in.ID = f.nextID
		f.nextID++
		f.items = append(f.items, in)
	}
	return f
}

func (f *fakeIngredients) find(id int64) int {
	return slices.IndexFunc(f.items, func(in recipe.Ingredient) bool { return in.ID == id })
}

func (f *fakeIngredients) findKey(key string) int {
	return slices.IndexFunc(f.items, func(in recipe.Ingredient) bool { return recipe.Key(in.Name) == key })
}

func (f *fakeIngredients) ListIngredients(context.Context) ([]recipe.Ingredient, error) {
	list := slices.Clone(f.items)
	slices.SortFunc(list, func(a, b recipe.Ingredient) int {
		return strings.Compare(recipe.Key(a.Name), recipe.Key(b.Name))
	})
	return list, nil
}

func (f *fakeIngredients) CreateIngredient(_ context.Context, name string, pantry bool) (recipe.Ingredient, error) {
	if i := f.findKey(recipe.Key(name)); i >= 0 {
		return f.items[i], recipe.ErrNameTaken
	}
	in := recipe.Ingredient{ID: f.nextID, Name: name, Pantry: pantry}
	f.nextID++
	f.items = append(f.items, in)
	return in, nil
}

func (f *fakeIngredients) UpdateIngredient(_ context.Context, id int64, p recipe.IngredientPatch) (recipe.Ingredient, error) {
	i := f.find(id)
	if i < 0 {
		return recipe.Ingredient{}, recipe.ErrNotFound
	}
	if p.Name != nil {
		if j := f.findKey(recipe.Key(*p.Name)); j >= 0 && j != i {
			return recipe.Ingredient{}, recipe.ErrNameTaken
		}
		f.items[i].Name = *p.Name
	}
	if p.Pantry != nil {
		f.items[i].Pantry = *p.Pantry
	}
	return f.items[i], nil
}

func (f *fakeIngredients) DeleteIngredient(_ context.Context, id int64) error {
	i := f.find(id)
	switch {
	case i < 0:
		return recipe.ErrNotFound
	case f.items[i].UsedBy > 0:
		return recipe.ErrInUse
	}
	f.items = slices.Delete(f.items, i, i+1)
	return nil
}

// catalogueHandler serves a catalogue of: 1 oignon (used by 2 recipes), 2 Échalote
// (unused), 3 Cumin (pantry, used by 1).
func catalogueHandler() (http.Handler, *fakeIngredients) {
	ing := newFakeIngredients(
		recipe.Ingredient{Name: "oignon", UsedBy: 2},
		recipe.Ingredient{Name: "Échalote"},
		recipe.Ingredient{Name: "Cumin", Pantry: true, UsedBy: 1},
	)
	cfg := testConfig()
	cfg.Store = fakeStore{fakeIngredients: ing}
	return NewHandler(cfg), ing
}

func TestIngredientRoutes(t *testing.T) {
	tests := []struct {
		name     string
		method   string
		path     string
		body     string
		wantCode int
		// wantError is the "error" code of an error answer; wantName the name of the
		// ingredient answered otherwise.
		wantError string
		wantName  string
	}{
		{"create", "POST", "/api/ingredients", `{"name":"  Lait   de coco "}`, 201, "", "Lait de coco"},
		{"CA6 create a taken name", "POST", "/api/ingredients", `{"name":"Oignon"}`, 409, "ingredient_exists", ""},
		{"create with accents of a taken name", "POST", "/api/ingredients", `{"name":"echalote"}`, 409, "ingredient_exists", ""},
		{"create an empty name", "POST", "/api/ingredients", `{"name":"   "}`, 422, "invalid_ingredient", ""},
		{"create 61 characters", "POST", "/api/ingredients", `{"name":"` + strings.Repeat("a", 61) + `"}`, 422, "invalid_ingredient", ""},
		{"create 60 characters", "POST", "/api/ingredients", `{"name":"` + strings.Repeat("é", 60) + `"}`, 201, "", strings.Repeat("é", 60)},
		{"create invalid JSON", "POST", "/api/ingredients", `{"name":`, 400, "invalid_json", ""},
		{"rename, case only", "PATCH", "/api/ingredients/1", `{"name":"Oignon"}`, 200, "", "Oignon"},
		{"rename to a taken name", "PATCH", "/api/ingredients/2", `{"name":"CUMIN"}`, 409, "ingredient_exists", ""},
		{"rename to an empty name", "PATCH", "/api/ingredients/2", `{"name":""}`, 422, "invalid_ingredient", ""},
		{"pantry only keeps the name", "PATCH", "/api/ingredients/1", `{"pantry":true}`, 200, "", "oignon"},
		{"patch an unknown id", "PATCH", "/api/ingredients/99", `{"pantry":true}`, 404, "not_found", ""},
		{"patch a non-numeric id", "PATCH", "/api/ingredients/abc", `{"pantry":true}`, 404, "not_found", ""},
		{"CA6 delete a used ingredient", "DELETE", "/api/ingredients/1", "", 409, "ingredient_in_use", ""},
		{"delete an unknown id", "DELETE", "/api/ingredients/99", "", 404, "not_found", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, _ := catalogueHandler()
			rec := apiRequest(h, tt.method, tt.path, tt.body)
			if rec.Code != tt.wantCode {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, tt.wantCode, rec.Body.String())
			}
			if tt.wantError != "" {
				if got := errorCode(t, rec); got != tt.wantError {
					t.Errorf("error = %q, want %q", got, tt.wantError)
				}
				return
			}
			var got ingredientJSON
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if got.Name != tt.wantName {
				t.Errorf("name = %q, want %q", got.Name, tt.wantName)
			}
		})
	}
}

// CA6 (API): the 409 of a taken name carries the existing ingredient, as stored.
func TestCreateTakenNameReturnsExisting(t *testing.T) {
	h, _ := catalogueHandler()
	rec := apiRequest(h, http.MethodPost, "/api/ingredients", `{"name":"Oignon"}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409", rec.Code)
	}
	var body ingredientExistsJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	want := ingredientJSON{ID: 1, Name: "oignon", UsedBy: 2}
	if body.Ingredient != want || body.Message == "" {
		t.Errorf("body = %+v, want the existing %+v and a message", body, want)
	}
}

func TestListIngredientsSortedByKey(t *testing.T) {
	h, _ := catalogueHandler()
	rec := apiRequest(h, http.MethodGet, "/api/ingredients", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var list []ingredientJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, in := range list {
		names = append(names, in.Name)
	}
	if want := []string{"Cumin", "Échalote", "oignon"}; !slices.Equal(names, want) {
		t.Errorf("names = %q, want %q", names, want)
	}
}

func TestListIngredientsEmptyIsArray(t *testing.T) {
	cfg := testConfig()
	rec := apiRequest(NewHandler(cfg), http.MethodGet, "/api/ingredients", "")
	if got := strings.TrimSpace(rec.Body.String()); got != "[]" {
		t.Errorf("body = %s, want []", got)
	}
}

func TestDeleteUnusedIngredient(t *testing.T) {
	h, ing := catalogueHandler()
	if rec := apiRequest(h, http.MethodDelete, "/api/ingredients/2", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204 (body %s)", rec.Code, rec.Body.String())
	}
	if ing.find(2) >= 0 {
		t.Error("Échalote still in the catalogue")
	}
}

func TestIngredientRoutesNeedSession(t *testing.T) {
	h, _ := catalogueHandler()
	routes := []struct{ method, path, body string }{
		{"GET", "/api/ingredients", ""},
		{"POST", "/api/ingredients", `{"name":"Riz"}`},
		{"PATCH", "/api/ingredients/1", `{"pantry":true}`},
		{"DELETE", "/api/ingredients/2", ""},
	}
	for _, rt := range routes {
		t.Run(rt.method, func(t *testing.T) {
			rec := send(h, rt.method, rt.path, rt.body, nil)
			if rec.Code != http.StatusUnauthorized {
				t.Errorf("status = %d, want 401", rec.Code)
			}
		})
	}
}
