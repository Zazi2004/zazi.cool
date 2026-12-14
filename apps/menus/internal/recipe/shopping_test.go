package recipe

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"
)

// line is a selection line of ingredient id for a recipe of base servings bought for
// servings.
func line(id int64, name string, pantry bool, q float64, u Unit, base, servings int) SelectionLine {
	l := SelectionLine{IngredientID: id, Name: name, Pantry: pantry, BaseServings: base, Servings: servings}
	if q > 0 {
		l.Quantity, l.Unit = ptr(q), ptr(u)
	}
	return l
}

// labels formats items as "Nom — display" (or "Nom"), with "[ ]" when unchecked.
func labels(items []ShoppingItem) []string {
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

// ca9 is the selection of CA9: the curry of CA1 for 4 and a riz cantonais (2 base
// servings) for 4.
func ca9() Selection {
	return Selection{
		Recipes: []SelectedRecipe{{1, "Curry de lentilles", 4}, {2, "Riz cantonais", 4}},
		Lines: []SelectionLine{
			line(10, "Lentilles corail", false, 200, Gram, 4, 4),
			line(11, "Oignon", false, 1, Piece, 4, 4),
			line(12, "Curry", true, 1, Tablespoon, 4, 4),
			line(13, "Riz", false, 150, Gram, 2, 4),
			line(11, "Oignon", false, 1, Piece, 2, 4),
			line(14, "Sel", true, 0, "", 2, 4),
		},
	}
}

func TestCA9ShoppingList(t *testing.T) {
	list := BuildShoppingList(ca9())
	if got, want := labels(list.ToBuy), []string{"Lentilles corail — 200 g", "Oignon — 3 pièces", "Riz — 300 g"}; !slices.Equal(got, want) {
		t.Errorf("toBuy = %q, want %q", got, want)
	}
	if got, want := labels(list.Pantry), []string{"[ ] Curry — 1 c. à soupe", "[ ] Sel"}; !slices.Equal(got, want) {
		t.Errorf("pantry = %q, want %q", got, want)
	}
	if want := "Lentilles corail — 200 g\nOignon — 3 pièces\nRiz — 300 g"; list.ExportText != want {
		t.Errorf("exportText = %q, want %q", list.ExportText, want)
	}
	if len(list.Recipes) != 2 || list.Extras == nil {
		t.Errorf("recipes = %+v, extras = %#v", list.Recipes, list.Extras)
	}
}

// CA10 through the list: amounts of one ingredient from several recipes are summed per
// family, then rounded.
func TestCA10ShoppingList(t *testing.T) {
	tests := []struct {
		name  string
		lines []SelectionLine
		want  string
	}{
		{"pieces and grams", []SelectionLine{
			line(1, "Oignon", false, 2, Piece, 4, 4),
			line(1, "Oignon", false, 100, Gram, 2, 2),
		}, "Oignon — 100 g + 2 pièces"},
		{"to kg", []SelectionLine{
			line(1, "Farine", false, 600, Gram, 4, 4),
			line(1, "Farine", false, 700, Gram, 6, 6),
		}, "Farine — 1,3 kg"},
		{"small mass", []SelectionLine{line(1, "Levure", false, 3, Gram, 4, 4)}, "Levure — 3 g"},
		{"halved", []SelectionLine{line(1, "Beurre", false, 25, Gram, 2, 1)}, "Beurre — 13 g"},
		{"one and a half", []SelectionLine{line(1, "Lait de coco", false, 40, Centiliter, 4, 6)}, "Lait de coco — 60 cl"},
		{"mixed volume units", []SelectionLine{
			line(1, "Lait de coco", false, 40, Centiliter, 4, 4),
			line(1, "Lait de coco", false, 200, Milliliter, 2, 2),
		}, "Lait de coco — 600 ml"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			list := BuildShoppingList(Selection{Lines: tt.lines})
			if got := labels(list.ToBuy); !slices.Equal(got, []string{tt.want}) {
				t.Errorf("toBuy = %q, want [%q]", got, tt.want)
			}
		})
	}
}

// CA11: unchecked « Riz », checked « Sel », free item « Papier toilette ».
func TestCA11ExportText(t *testing.T) {
	sel := ca9()
	sel.Choices = map[int64]bool{13: false, 14: true}
	sel.Extras = []Extra{{ID: 1, Label: "Papier toilette"}}
	list := BuildShoppingList(sel)
	want := "Lentilles corail — 200 g\nOignon — 3 pièces\nSel\nPapier toilette"
	if list.ExportText != want {
		t.Errorf("exportText = %q, want %q", list.ExportText, want)
	}
	if strings.Contains(list.ExportText, "Riz") {
		t.Error("exportText contains the unchecked Riz")
	}
}

func TestShoppingListOrderAndChoices(t *testing.T) {
	sel := Selection{
		Lines: []SelectionLine{
			line(1, "œufs", false, 6, Piece, 4, 4),
			line(2, "Échalote", false, 2, Piece, 4, 4),
			line(3, "ail", false, 0, "", 4, 4),
			line(4, "Cumin", true, 1, Teaspoon, 4, 4),
		},
		// A choice equal to the default is harmless; one on an ingredient that is not in
		// the list is ignored.
		Choices: map[int64]bool{1: true, 4: true, 99: false},
		Extras:  []Extra{{2, "Éponges"}, {1, "Piles AA"}},
	}
	list := BuildShoppingList(sel)
	if got, want := labels(list.ToBuy), []string{"ail", "Échalote — 2 pièces", "œufs — 6 pièces"}; !slices.Equal(got, want) {
		t.Errorf("toBuy = %q, want %q (key order: accents ignored, œ = oe)", got, want)
	}
	want := "ail\nCumin — 1 c. à café\nÉchalote — 2 pièces\nœufs — 6 pièces\nÉponges\nPiles AA"
	if list.ExportText != want {
		t.Errorf("exportText = %q, want %q (sections merged, extras in typed order)", list.ExportText, want)
	}
}

func TestEmptyShoppingList(t *testing.T) {
	list := BuildShoppingList(Selection{})
	if list.Recipes == nil || list.ToBuy == nil || list.Pantry == nil || list.Extras == nil {
		t.Errorf("nil slice in %#v: JSON would get null", list)
	}
	if list.ExportText != "" {
		t.Errorf("exportText = %q, want empty", list.ExportText)
	}
}

func TestExtraLabel(t *testing.T) {
	tests := []struct {
		raw, want string
		ok        bool
	}{
		{"  Papier toilette ", "Papier toilette", true},
		{"Sel  &  poivre", "Sel  &  poivre", true},
		{strings.Repeat("é", 80), strings.Repeat("é", 80), true},
		{"", "", false},
		{"   ", "", false},
		{strings.Repeat("a", 81), "", false},
	}
	for _, tt := range tests {
		got, err := ExtraLabel(tt.raw)
		if (err == nil) != tt.ok || got != tt.want {
			t.Errorf("ExtraLabel(%q) = %q, %v; want %q, ok %v", tt.raw, got, err, tt.want, tt.ok)
		}
	}
}

func TestShortcutURL(t *testing.T) {
	text := "Crème fraîche — 20 cl\nSel & poivre = 1+1\nPapier toilette"
	got := ShortcutURL("Courses zazi", text)
	want := "shortcuts://run-shortcut?name=Courses%20zazi&input=text&text=" +
		"Cr%C3%A8me%20fra%C3%AEche%20%E2%80%94%2020%20cl%0ASel%20%26%20poivre%20%3D%201%2B1%0APapier%20toilette"
	if got != want {
		t.Errorf("ShortcutURL =\n%s\nwant\n%s", got, want)
	}
	if strings.Contains(got, "+") {
		t.Error("URL contains +: Shortcuts would not read it as a space")
	}
	// A standard query parser gets the two values back unchanged.
	u, err := url.Parse(got)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if q.Get("name") != "Courses zazi" || q.Get("input") != "text" || q.Get("text") != text {
		t.Errorf("parsed query = %v", q)
	}
}

// §11: a list of 60 items gives an URL of a few KB at most.
func TestShortcutURLLength(t *testing.T) {
	var sel Selection
	for i := range 60 {
		sel.Lines = append(sel.Lines, line(int64(i), fmt.Sprintf("Ingrédient numéro %d", i), false, 250, Gram, 4, 4))
	}
	list := BuildShoppingList(sel)
	u := ShortcutURL("Courses zazi", list.ExportText)
	if n := len(u); n > 4096 {
		t.Errorf("URL of 60 items is %d bytes, want at most 4 KB", n)
	} else {
		t.Logf("URL of 60 items: %d bytes", n)
	}
}
