package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"zazi.cool/menus/internal/images/imagestest"
)

// apiRequest sends a request with a valid session cookie.
func apiRequest(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, withSession(req))
	return rec
}

// Golden files (CA15): the JSON the real handlers produce for each response type,
// written next to the front, whose tests check it against the TypeScript types. A field
// renamed on one side only breaks `make test` (type check of the front). Each new
// response type adds its golden here and its check in web/src/golden.test.ts.
func TestGoldenFiles(t *testing.T) {
	h := NewHandler(testConfig())
	writeGolden(t, "session", apiRequest(h, http.MethodGet, "/api/session", ""))
	writeGolden(t, "ingredient", apiRequest(h, http.MethodPost, "/api/ingredients", `{"name":"Lait de coco"}`))

	catalogue, _ := catalogueHandler()
	writeGolden(t, "ingredient-list", apiRequest(catalogue, http.MethodGet, "/api/ingredients", ""))

	recipes := fakeRecipesHandler()
	writeGolden(t, "recipe", apiRequest(recipes, http.MethodGet, "/api/recipes/1?servings=6", ""))
	writeGolden(t, "recipe-list", apiRequest(recipes, http.MethodGet, "/api/recipes", ""))

	writeGolden(t, "shopping-list", apiRequest(fakeShoppingHandler(), http.MethodGet, "/api/shopping", ""))
	writeGolden(t, "photo", uploadPhoto(t, photosHandler(), imagestest.JPEG(t, imagestest.Gradient(40, 30))))
}

func writeGolden(t *testing.T, name string, rec *httptest.ResponseRecorder) {
	t.Helper()
	if rec.Code != http.StatusOK && rec.Code != http.StatusCreated {
		t.Fatalf("%s: status %d (%s)", name, rec.Code, rec.Body.String())
	}
	var out bytes.Buffer
	if err := json.Indent(&out, bytes.TrimSpace(rec.Body.Bytes()), "", "  "); err != nil {
		t.Fatal(err)
	}
	out.WriteByte('\n')
	dir := filepath.Join("..", "..", "web", "src", "golden")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name+".json"), out.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}
