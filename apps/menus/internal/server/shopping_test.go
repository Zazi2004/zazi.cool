package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"zazi.cool/menus/internal/auth"
	"zazi.cool/menus/internal/recipe"
	"zazi.cool/menus/internal/store"
)

// fakeShopping answers the shopping routes with a fixed selection: enough for the golden
// file and the routes that never reach the store. Writes succeed and change nothing.
type fakeShopping struct {
	sel recipe.Selection
}

func (f *fakeShopping) Selection(context.Context) (recipe.Selection, error) { return f.sel, nil }
func (f *fakeShopping) SelectRecipe(context.Context, int64, *int) error     { return nil }
func (f *fakeShopping) UnselectRecipe(context.Context, int64) error         { return nil }
func (f *fakeShopping) SetChoice(context.Context, int64, bool) error        { return nil }
func (f *fakeShopping) AddExtra(context.Context, string) error              { return nil }
func (f *fakeShopping) DeleteExtra(context.Context, int64) error            { return nil }
func (f *fakeShopping) ClearSelection(context.Context) error                { return nil }

// fakeShoppingHandler serves the selection of CA9 and CA11: the curry for 4, the riz
// cantonais (2 servings) for 4, « Riz » unchecked, « Sel » checked, one free item.
func fakeShoppingHandler() http.Handler {
	line := func(id int64, name string, pantry bool, q float64, u recipe.Unit, base int) recipe.SelectionLine {
		l := recipe.SelectionLine{IngredientID: id, Name: name, Pantry: pantry, BaseServings: base, Servings: 4}
		if q > 0 {
			l.Quantity, l.Unit = ptr(q), ptr(u)
		}
		return l
	}
	sel := recipe.Selection{
		Recipes: []recipe.SelectedRecipe{{RecipeID: 1, Title: "Curry de lentilles", Servings: 4}, {RecipeID: 2, Title: "Riz cantonais", Servings: 4}},
		Lines: []recipe.SelectionLine{
			line(1, "Lentilles corail", false, 200, recipe.Gram, 4),
			line(2, "Oignon", false, 1, recipe.Piece, 4),
			line(3, "Curry", true, 1, recipe.Tablespoon, 4),
			line(5, "Riz", false, 150, recipe.Gram, 2),
			line(2, "Oignon", false, 1, recipe.Piece, 2),
			line(4, "Sel", true, 0, "", 2),
		},
		Choices: map[int64]bool{5: false, 4: true},
		Extras:  []recipe.Extra{{ID: 1, Label: "Papier toilette"}},
	}
	cfg := testConfig()
	cfg.Store = fakeStore{fakeShopping: &fakeShopping{sel: sel}}
	return NewHandler(cfg)
}

func decodeList(t *testing.T, rec *httptest.ResponseRecorder) shoppingListJSON {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d %s, want 200", rec.Code, rec.Body.String())
	}
	var list shoppingListJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}
	return list
}

func items(list []shoppingItemJSON) []string {
	out := []string{}
	for _, it := range list {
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

// ca9 creates the two recipes of CA9 through the API and returns their ids and the ids
// of the ingredients by name.
func ca9(t *testing.T, h http.Handler, st *store.Store) (curryID, rizID int64, ing map[string]int64) {
	t.Helper()
	ing = map[string]int64{}
	for _, n := range []string{"Lentilles corail", "Oignon", "Riz"} {
		ing[n] = seedIngredient(t, st, n, false)
	}
	for _, n := range []string{"Curry", "Sel"} {
		ing[n] = seedIngredient(t, st, n, true)
	}
	create := func(in recipeInputJSON) int64 {
		rec := apiRequest(h, http.MethodPost, "/api/recipes", mustJSON(t, in))
		if rec.Code != http.StatusCreated {
			t.Fatalf("create %s = %d %s", in.Title, rec.Code, rec.Body.String())
		}
		return decodeRecipe(t, rec.Body.Bytes()).ID
	}
	curryID = create(curryInput(ing["Lentilles corail"], ing["Oignon"], ing["Curry"]))
	rizID = create(recipeInputJSON{
		Title: "Riz cantonais", Servings: 2,
		Ingredients: []recipeLineInputJSON{
			{IngredientID: ing["Riz"], Quantity: ptr(150.0), Unit: ptr(recipe.Gram)},
			{IngredientID: ing["Oignon"], Quantity: ptr(1.0), Unit: ptr(recipe.Piece)},
			{IngredientID: ing["Sel"]},
		},
	})
	return curryID, rizID, ing
}

func TestCA9ShoppingAPI(t *testing.T) {
	h, st := dbHandler(t)
	curryID, rizID, _ := ca9(t, h, st)

	empty := decodeList(t, apiRequest(h, http.MethodGet, "/api/shopping", ""))
	if len(empty.Recipes)+len(empty.ToBuy)+len(empty.Pantry)+len(empty.Extras) != 0 || empty.ExportText != "" {
		t.Errorf("empty list = %+v", empty)
	}

	decodeList(t, apiRequest(h, http.MethodPut, fmt.Sprintf("/api/shopping/recipes/%d", curryID), `{"servings":4}`))
	// No body: the recipe's own servings.
	list := decodeList(t, apiRequest(h, http.MethodPut, fmt.Sprintf("/api/shopping/recipes/%d", rizID), ""))
	if list.Recipes[1].Servings != 2 {
		t.Errorf("servings without body = %d, want 2", list.Recipes[1].Servings)
	}
	list = decodeList(t, apiRequest(h, http.MethodPut, fmt.Sprintf("/api/shopping/recipes/%d", rizID), `{"servings":4}`))

	if got, want := items(list.ToBuy), []string{"Lentilles corail — 200 g", "Oignon — 3 pièces", "Riz — 300 g"}; !slices.Equal(got, want) {
		t.Errorf("toBuy = %q, want %q", got, want)
	}
	if got, want := items(list.Pantry), []string{"[ ] Curry — 1 c. à soupe", "[ ] Sel"}; !slices.Equal(got, want) {
		t.Errorf("pantry = %q, want %q", got, want)
	}
	if list.Recipes[0].Title != "Curry de lentilles" || list.Recipes[1].Servings != 4 {
		t.Errorf("recipes = %+v", list.Recipes)
	}
}

// CA11 through the API: « Riz » unchecked, « Sel » checked, « Papier toilette » added.
func TestCA11ShoppingAPI(t *testing.T) {
	h, st := dbHandler(t)
	curryID, rizID, ing := ca9(t, h, st)
	for _, id := range []int64{curryID, rizID} {
		decodeList(t, apiRequest(h, http.MethodPut, fmt.Sprintf("/api/shopping/recipes/%d", id), `{"servings":4}`))
	}
	decodeList(t, apiRequest(h, http.MethodPut, fmt.Sprintf("/api/shopping/items/%d", ing["Riz"]), `{"checked":false}`))
	decodeList(t, apiRequest(h, http.MethodPut, fmt.Sprintf("/api/shopping/items/%d", ing["Sel"]), `{"checked":true}`))
	list := decodeList(t, apiRequest(h, http.MethodPost, "/api/shopping/extras", `{"label":"Papier toilette"}`))

	want := "Lentilles corail — 200 g\nOignon — 3 pièces\nSel\nPapier toilette"
	if list.ExportText != want {
		t.Errorf("exportText = %q, want %q", list.ExportText, want)
	}
	if got := items(list.ToBuy); !slices.Contains(got, "[ ] Riz — 300 g") {
		t.Errorf("toBuy = %q, want Riz unchecked", got)
	}
	if got := items(list.Pantry); !slices.Contains(got, "Sel") {
		t.Errorf("pantry = %q, want Sel checked", got)
	}
	if want := recipe.ShortcutURL("Courses zazi", want); list.ShortcutURL != want {
		t.Errorf("shortcutUrl = %q, want %q", list.ShortcutURL, want)
	}
	if !strings.HasPrefix(list.ShortcutURL, "shortcuts://run-shortcut?name=Courses%20zazi&input=text&text=Lentilles%20corail%20%E2%80%94%20200%20g%0A") {
		t.Errorf("shortcutUrl = %q", list.ShortcutURL)
	}
}

// CA3: deleting a selected recipe removes it from the shopping list.
func TestCA3DeleteSelectedRecipe(t *testing.T) {
	h, st := dbHandler(t)
	curryID, rizID, _ := ca9(t, h, st)
	for _, id := range []int64{curryID, rizID} {
		decodeList(t, apiRequest(h, http.MethodPut, fmt.Sprintf("/api/shopping/recipes/%d", id), ""))
	}
	if rec := apiRequest(h, http.MethodDelete, fmt.Sprintf("/api/recipes/%d", rizID), ""); rec.Code != http.StatusNoContent {
		t.Fatalf("delete = %d %s", rec.Code, rec.Body.String())
	}
	list := decodeList(t, apiRequest(h, http.MethodGet, "/api/shopping", ""))
	if len(list.Recipes) != 1 || list.Recipes[0].RecipeID != curryID {
		t.Errorf("recipes = %+v, want the curry only", list.Recipes)
	}
	if got := items(list.ToBuy); slices.ContainsFunc(got, func(s string) bool { return strings.HasPrefix(s, "Riz") }) {
		t.Errorf("toBuy = %q still has the rice", got)
	}
}

// realAuthHandler serves the API on st with the real session manager: each login is a
// new session, as on another device.
func realAuthHandler(t *testing.T, st *store.Store) (http.Handler, func() *http.Cookie) {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte("secret"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	cfg := testConfig()
	cfg.Store = st
	cfg.Auth = auth.NewManager(string(hash), st, true)
	h := NewHandler(cfg)
	login := func() *http.Cookie {
		t.Helper()
		rec := send(h, http.MethodPost, "/api/login", `{"password":"secret"}`, nil)
		cookies := rec.Result().Cookies()
		if rec.Code != http.StatusNoContent || len(cookies) != 1 {
			t.Fatalf("login = %d %s, cookies %v", rec.Code, rec.Body.String(), cookies)
		}
		return cookies[0]
	}
	return h, login
}

// as sends a request with the given session cookie.
func as(h http.Handler, c *http.Cookie, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	req.AddCookie(c)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// CA12: the selection built in one session is the same in another one, survives what is
// not « Nouvelle liste » (reads, a logout, a restart) and is empty after it.
func TestCA12SelectionSharedAcrossSessions(t *testing.T) {
	h, st := dbHandler(t)
	curryID, rizID, ing := ca9(t, h, st)

	computer, login := realAuthHandler(t, st)
	desk := login()
	as(computer, desk, http.MethodPut, fmt.Sprintf("/api/shopping/recipes/%d", curryID), `{"servings":6}`)
	as(computer, desk, http.MethodPut, fmt.Sprintf("/api/shopping/recipes/%d", rizID), "")
	as(computer, desk, http.MethodPut, fmt.Sprintf("/api/shopping/items/%d", ing["Riz"]), `{"checked":false}`)
	built := as(computer, desk, http.MethodPost, "/api/shopping/extras", `{"label":"Papier toilette"}`)
	if built.Code != http.StatusOK {
		t.Fatalf("build = %d %s", built.Code, built.Body.String())
	}

	// Another device: a new session, and a new process on the same database.
	phoneHandler, phoneLogin := realAuthHandler(t, st)
	phone := phoneLogin()
	if phone.Value == desk.Value {
		t.Fatal("both logins got the same session")
	}
	if got := as(phoneHandler, phone, http.MethodGet, "/api/shopping", ""); got.Body.String() != built.Body.String() {
		t.Errorf("phone sees\n%s\nwant\n%s", got.Body.String(), built.Body.String())
	}

	if rec := as(computer, desk, http.MethodPost, "/api/logout", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("logout = %d", rec.Code)
	}
	if got := as(phoneHandler, phone, http.MethodGet, "/api/shopping", ""); got.Body.String() != built.Body.String() {
		t.Errorf("after the other device logged out:\n%s", got.Body.String())
	}

	cleared := decodeList(t, as(phoneHandler, phone, http.MethodDelete, "/api/shopping", ""))
	if len(cleared.Recipes)+len(cleared.ToBuy)+len(cleared.Pantry)+len(cleared.Extras) != 0 || cleared.ExportText != "" {
		t.Errorf("after DELETE /api/shopping = %+v", cleared)
	}
	again := decodeList(t, as(computer, login(), http.MethodGet, "/api/shopping", ""))
	if len(again.Recipes)+len(again.Extras) != 0 {
		t.Errorf("other session after DELETE = %+v", again)
	}
}

// queryCounter counts the statements a pool sends (pgx tracer).
type queryCounter struct{ n atomic.Int32 }

func (c *queryCounter) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	c.n.Add(1)
	return ctx
}

func (c *queryCounter) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

// NF5: with 10 recipes of 15 lines selected, adding one or changing its servings answers
// the recomputed list in less than 200 ms, with as many queries as for one recipe.
func TestNF5SelectionSpeed(t *testing.T) {
	_, st, pool := dbHandlerWithPool(t)
	ctx := context.Background()
	var ingredients []int64
	for i := range 40 {
		ingredients = append(ingredients, seedIngredient(t, st, fmt.Sprintf("Ingrédient %02d", i), i%5 == 0))
	}
	var recipes []int64
	for r := range 10 {
		in := recipe.Input{Title: fmt.Sprintf("Recette %02d", r), Servings: 4}
		for l := range 15 {
			// Overlapping ingredients so that lines are really summed.
			in.Ingredients = append(in.Ingredients, recipe.LineInput{
				IngredientID: ingredients[(r*3+l)%len(ingredients)], Quantity: ptr(float64(50 + l)), Unit: ptr(recipe.Gram),
			})
		}
		in, err := in.Validate()
		if err != nil {
			t.Fatal(err)
		}
		rec, err := st.CreateRecipe(ctx, in)
		if err != nil {
			t.Fatal(err)
		}
		recipes = append(recipes, rec.ID)
	}

	counter := &queryCounter{}
	cfg := pool.Config()
	cfg.ConnConfig.Tracer = counter
	counted, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(counted.Close)
	hcfg := testConfig()
	hcfg.Store = store.New(counted)
	h := NewHandler(hcfg)

	put := func(id int64, body string) (time.Duration, int32) {
		t.Helper()
		counter.n.Store(0)
		start := time.Now()
		rec := apiRequest(h, http.MethodPut, fmt.Sprintf("/api/shopping/recipes/%d", id), body)
		elapsed := time.Since(start)
		if rec.Code != http.StatusOK {
			t.Fatalf("put = %d %s", rec.Code, rec.Body.String())
		}
		return elapsed, counter.n.Load()
	}

	_, first := put(recipes[0], "")
	for _, id := range recipes[1:9] {
		put(id, "")
	}
	added, addQueries := put(recipes[9], "")
	changed, changeQueries := put(recipes[9], `{"servings":8}`)
	t.Logf("10 recipes: add %v (%d queries), servings %v (%d queries)", added, addQueries, changed, changeQueries)

	if addQueries != first || changeQueries != first {
		t.Errorf("queries: %d with 1 recipe, %d and %d with 10, want the same", first, addQueries, changeQueries)
	}
	if first != 5 {
		t.Errorf("a selection write ran %d queries, want 5 (1 write + 4 reads)", first)
	}
	for _, d := range []time.Duration{added, changed} {
		if d >= 200*time.Millisecond {
			t.Errorf("answered in %v, want < 200 ms", d)
		}
	}
	list := decodeList(t, apiRequest(h, http.MethodGet, "/api/shopping", ""))
	if len(list.Recipes) != 10 || len(list.ToBuy)+len(list.Pantry) != len(ingredients) {
		t.Errorf("list has %d recipes and %d items", len(list.Recipes), len(list.ToBuy)+len(list.Pantry))
	}
}

func TestShoppingValidation(t *testing.T) {
	h, st := dbHandler(t)
	curryID, _, ing := ca9(t, h, st)
	recipePath := fmt.Sprintf("/api/shopping/recipes/%d", curryID)
	tests := []struct {
		name, method, path, body string
		wantCode                 int
		wantError                string
	}{
		{"0 servings", http.MethodPut, recipePath, `{"servings":0}`, 422, "invalid_servings"},
		{"51 servings", http.MethodPut, recipePath, `{"servings":51}`, 422, "invalid_servings"},
		{"servings not a whole number", http.MethodPut, recipePath, `{"servings":2.5}`, 400, "invalid_json"},
		{"unknown recipe", http.MethodPut, "/api/shopping/recipes/999", `{}`, 404, "not_found"},
		{"recipe id not a number", http.MethodPut, "/api/shopping/recipes/abc", `{}`, 404, "not_found"},
		{"unselect a recipe not selected", http.MethodDelete, recipePath, "", 404, "not_found"},
		{"empty label", http.MethodPost, "/api/shopping/extras", `{"label":"  "}`, 422, "invalid_extra"},
		{"label of 81 characters", http.MethodPost, "/api/shopping/extras", `{"label":"` + strings.Repeat("é", 81) + `"}`, 422, "invalid_extra"},
		{"no label", http.MethodPost, "/api/shopping/extras", `{}`, 422, "invalid_extra"},
		{"unknown extra", http.MethodDelete, "/api/shopping/extras/999", "", 404, "not_found"},
		{"item not in the list", http.MethodPut, fmt.Sprintf("/api/shopping/items/%d", ing["Riz"]), `{"checked":false}`, 404, "not_found"},
		{"unknown item", http.MethodPut, "/api/shopping/items/999", `{"checked":false}`, 404, "not_found"},
		{"choice without checked", http.MethodPut, fmt.Sprintf("/api/shopping/items/%d", ing["Riz"]), `{}`, 422, "invalid_choice"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := apiRequest(h, tt.method, tt.path, tt.body)
			if rec.Code != tt.wantCode || errorCode(t, rec) != tt.wantError {
				t.Errorf("%s %s = %d %s, want %d %s", tt.method, tt.path, rec.Code, rec.Body.String(), tt.wantCode, tt.wantError)
			}
		})
	}

	// The 51st free item is refused; the 50 first are kept.
	for i := range recipe.MaxExtras {
		if rec := apiRequest(h, http.MethodPost, "/api/shopping/extras", fmt.Sprintf(`{"label":"Article %d"}`, i+1)); rec.Code != http.StatusOK {
			t.Fatalf("extra %d = %d %s", i+1, rec.Code, rec.Body.String())
		}
	}
	rec := apiRequest(h, http.MethodPost, "/api/shopping/extras", `{"label":"Un de trop"}`)
	if rec.Code != http.StatusUnprocessableEntity || errorCode(t, rec) != "invalid_extra" {
		t.Errorf("extra 51 = %d %s, want 422 invalid_extra", rec.Code, rec.Body.String())
	}
	if list := decodeList(t, apiRequest(h, http.MethodGet, "/api/shopping", "")); len(list.Extras) != recipe.MaxExtras {
		t.Errorf("%d extras, want %d", len(list.Extras), recipe.MaxExtras)
	}
}

func TestShoppingRoutesNeedSession(t *testing.T) {
	h := fakeShoppingHandler()
	for _, tt := range []struct{ method, path string }{
		{http.MethodGet, "/api/shopping"},
		{http.MethodDelete, "/api/shopping"},
		{http.MethodPut, "/api/shopping/recipes/1"},
		{http.MethodDelete, "/api/shopping/recipes/1"},
		{http.MethodPut, "/api/shopping/items/1"},
		{http.MethodPost, "/api/shopping/extras"},
		{http.MethodDelete, "/api/shopping/extras/1"},
	} {
		if rec := send(h, tt.method, tt.path, `{}`, nil); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s without session = %d, want 401", tt.method, tt.path, rec.Code)
		}
	}
}

// The golden selection gives the CA9 list with the CA11 choices; arrays are never null.
func TestFakeShoppingList(t *testing.T) {
	list := decodeList(t, apiRequest(fakeShoppingHandler(), http.MethodGet, "/api/shopping", ""))
	if got, want := items(list.ToBuy), []string{"Lentilles corail — 200 g", "Oignon — 3 pièces", "[ ] Riz — 300 g"}; !slices.Equal(got, want) {
		t.Errorf("toBuy = %q, want %q", got, want)
	}
	if list.ExportText != "Lentilles corail — 200 g\nOignon — 3 pièces\nSel\nPapier toilette" {
		t.Errorf("exportText = %q", list.ExportText)
	}
	empty := httptest.NewRecorder()
	writeJSON(empty, http.StatusOK, toShoppingListJSON(recipe.BuildShoppingList(recipe.Selection{}), "Courses zazi"))
	if strings.Contains(empty.Body.String(), "null") {
		t.Errorf("empty list = %s, want [] rather than null", empty.Body.String())
	}
}
