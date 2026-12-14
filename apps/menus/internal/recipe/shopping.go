package recipe

import (
	"cmp"
	"net/url"
	"slices"
	"strings"
	"unicode/utf8"
)

// Bounds of the selection (spec §4 « Sélection »).
const (
	MaxExtras     = 50
	MaxExtraLabel = 80
)

// ErrTooManyExtras: the selection already holds MaxExtras free items.
var ErrTooManyExtras = &ValidationError{Message: "La liste compte déjà 50 articles libres."}

// SelectedRecipe is a recipe of the selection with the servings it is bought for.
type SelectedRecipe struct {
	RecipeID int64
	Title    string
	Servings int
}

// SelectionLine is an ingredient line of a selected recipe, with what the shopping list
// needs to scale it and sort it.
type SelectionLine struct {
	IngredientID int64
	Name         string
	Pantry       bool
	Quantity     *float64 // nil when the line has no quantity
	Unit         *Unit
	BaseServings int // servings of the recipe
	Servings     int // servings chosen in the selection
}

// Extra is a free item of the selection.
type Extra struct {
	ID    int64
	Label string
}

// Selection is the stored selection: recipes in the order they were added, the lines of
// all of them, the choices that differ from the default and the free items in the order
// they were typed.
type Selection struct {
	Recipes []SelectedRecipe
	Lines   []SelectionLine
	Choices map[int64]bool // ingredient id → checked
	Extras  []Extra
}

// ShoppingItem is one ingredient of the shopping list, summed over every recipe.
type ShoppingItem struct {
	IngredientID int64
	Name         string
	Pantry       bool
	Display      string // "100 g + 2 pièces", "" when no line has a quantity
	Checked      bool
}

// ShoppingList is the list computed from a selection (spec §7). Slices are never nil.
type ShoppingList struct {
	Recipes    []SelectedRecipe
	ToBuy      []ShoppingItem // normal ingredients, sorted by key
	Pantry     []ShoppingItem // pantry ingredients, sorted by key
	Extras     []Extra
	ExportText string
}

// DefaultChecked is the state of an item the user has not touched: checked for a normal
// ingredient, unchecked for a pantry one. Only choices that differ are stored.
func DefaultChecked(pantry bool) bool {
	return !pantry
}

// ExtraLabel returns the free item to store: surrounding spaces removed, 1 to
// MaxExtraLabel characters. Inner spaces are kept: the label is exported as typed.
func ExtraLabel(raw string) (string, error) {
	label := strings.TrimSpace(raw)
	if n := utf8.RuneCountInString(label); n == 0 || n > MaxExtraLabel {
		return "", invalid("Un article libre fait de 1 à %d caractères.", MaxExtraLabel)
	}
	return label, nil
}

// BuildShoppingList adds up the lines of the selection per ingredient (Aggregate), splits
// the items between « À acheter » and « À vérifier dans le placard », applies the stored
// choices and builds the exported text. Notes are not part of the list.
func BuildShoppingList(sel Selection) ShoppingList {
	// Group the lines by ingredient, keeping the first one seen for the name and flag.
	type group struct {
		item    ShoppingItem
		amounts []Amount
	}
	groups := map[int64]*group{}
	for _, l := range sel.Lines {
		g, ok := groups[l.IngredientID]
		if !ok {
			g = &group{item: ShoppingItem{IngredientID: l.IngredientID, Name: l.Name, Pantry: l.Pantry}}
			groups[l.IngredientID] = g
		}
		if l.Quantity != nil && l.Unit != nil {
			g.amounts = append(g.amounts, Amount{
				Quantity: *l.Quantity, Unit: *l.Unit, BaseServings: l.BaseServings, Servings: l.Servings,
			})
		}
	}

	items := make([]ShoppingItem, 0, len(groups))
	for _, g := range groups {
		item := g.item
		item.Display = Aggregate(g.amounts)
		item.Checked = DefaultChecked(item.Pantry)
		if checked, ok := sel.Choices[item.IngredientID]; ok {
			item.Checked = checked
		}
		items = append(items, item)
	}
	sortItems(items)

	list := ShoppingList{
		Recipes: nonNil(sel.Recipes),
		ToBuy:   []ShoppingItem{},
		Pantry:  []ShoppingItem{},
		Extras:  nonNil(sel.Extras),
	}
	for _, item := range items {
		if item.Pantry {
			list.Pantry = append(list.Pantry, item)
		} else {
			list.ToBuy = append(list.ToBuy, item)
		}
	}
	list.ExportText = exportText(items, list.Extras)
	return list
}

// sortItems sorts by key (case and accents ignored), then by id so that two ingredients
// with the same key, which the catalogue forbids, would still have a stable order.
func sortItems(items []ShoppingItem) {
	slices.SortFunc(items, func(a, b ShoppingItem) int {
		return cmp.Or(strings.Compare(Key(a.Name), Key(b.Name)), cmp.Compare(a.IngredientID, b.IngredientID))
	})
}

// exportText builds the text sent to Reminders (spec §4 « Texte exporté »): one line per
// checked item, ingredients of both sections in key order, then the free items in the
// order they were typed; "Nom — display" or "Nom" alone; no trailing line break.
func exportText(sorted []ShoppingItem, extras []Extra) string {
	var lines []string
	for _, item := range sorted {
		if !item.Checked {
			continue
		}
		if item.Display == "" {
			lines = append(lines, item.Name)
		} else {
			lines = append(lines, item.Name+" — "+item.Display)
		}
	}
	for _, e := range extras {
		lines = append(lines, e.Label)
	}
	return strings.Join(lines, "\n")
}

// ShortcutURL returns the URL that runs the Apple Shortcut name with text as input.
func ShortcutURL(name, text string) string {
	return "shortcuts://run-shortcut?name=" + escapeQueryValue(name) +
		"&input=text&text=" + escapeQueryValue(text)
}

// escapeQueryValue escapes a query value with %20 for spaces: Shortcuts does not decode
// the + that url.QueryEscape writes. url.PathEscape would give %20 too but leaves "&",
// "=" and "+" as is, so a free item « Sel & poivre » would cut the text short. A literal
// + is already %2B after QueryEscape, so every + left is a space.
func escapeQueryValue(s string) string {
	return strings.ReplaceAll(url.QueryEscape(s), "+", "%20")
}

// nonNil returns s, or an empty slice when s is nil, so that JSON gets [] and not null.
func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
