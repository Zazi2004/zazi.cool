package recipe

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

var keyCases = []struct{ in, want string }{
	{"Crème brûlée", "creme brulee"},
	{"Œufs", "oeufs"},
	{"Oignon", "oignon"},
	{"Lentilles   corail", "lentilles corail"},
	{"  Riz  ", "riz"},
	{"ÉCHALOTE", "echalote"},
	{"À la française", "a la francaise"},
	{"Cœur d'artichaut", "coeur d'artichaut"},
	{"Ex æquo", "ex aequo"},
	{"Pâte brisée", "pate brisee"},
	{"Maïs", "mais"},
	{"Noël", "noel"},
	{"Gâteau à l'ananas", "gateau a l'ananas"},
	{"Crème fraîche", "creme fraiche"},
	{"Côte de bœuf", "cote de boeuf"},
	{"Piña colada", "piña colada"}, // letters outside the French table are kept
	{"Ùn Ûn Ün Ÿ Ç Ê Ë Î Ï Ô Ö Â Ä È Æ", "un un un y c e e i i o o a a e ae"},
	{"curry\tde\nlentilles", "curry de lentilles"},
	{"pois chiches", "pois chiches"}, // non-breaking space
	{"   ", ""},
	{"", ""},
}

func TestKey(t *testing.T) {
	for _, tc := range keyCases {
		if got := Key(tc.in); got != tc.want {
			t.Errorf("Key(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// Two names differing only by case, accents or spaces share a key (uniqueness rule).
func TestKeySameName(t *testing.T) {
	pairs := [][2]string{
		{"Curry de lentilles", "curry de LENTILLES"},
		{"Oignon", "oignon"},
		{"Crème brûlée", "creme  brulee"},
		{"Œufs", "oeufs"},
	}
	for _, p := range pairs {
		if Key(p[0]) != Key(p[1]) {
			t.Errorf("Key(%q) = %q, Key(%q) = %q, want equal", p[0], Key(p[0]), p[1], Key(p[1]))
		}
	}
}

// TestFoldGolden writes web/src/golden/fold.json, the input → key pairs above, so that
// the front's search (fold, T6) can be checked against the Go key. Commit the file.
func TestFoldGolden(t *testing.T) {
	type pair struct {
		Input string `json:"input"`
		Key   string `json:"key"`
	}
	pairs := make([]pair, 0, len(keyCases))
	for _, tc := range keyCases {
		pairs = append(pairs, pair{Input: tc.in, Key: Key(tc.in)})
	}
	out, err := json.MarshalIndent(pairs, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join("..", "..", "web", "src", "golden")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "fold.json"), append(out, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}
