package server

import (
	"errors"
	"net/http"

	"zazi.cool/menus/internal/recipe"
)

const (
	msgRecipeNotSelected = "Cette recette n'est pas dans la liste."
	msgItemNotInList     = "Cet ingrédient n'est pas dans la liste."
	msgExtraGone         = "Cet article n'est plus dans la liste."
	msgChoiceMissing     = "Indique si l'article est coché."
)

// The JSON types of spec §7 for the shopping list.

type shoppingRecipeJSON struct {
	RecipeID int64  `json:"recipeId"`
	Title    string `json:"title"`
	Servings int    `json:"servings"`
}

type shoppingItemJSON struct {
	IngredientID int64  `json:"ingredientId"`
	Name         string `json:"name"`
	Pantry       bool   `json:"pantry"`
	Display      string `json:"display"`
	Checked      bool   `json:"checked"`
}

type extraJSON struct {
	ID    int64  `json:"id"`
	Label string `json:"label"`
}

type shoppingListJSON struct {
	Recipes     []shoppingRecipeJSON `json:"recipes"`
	ToBuy       []shoppingItemJSON   `json:"toBuy"`
	Pantry      []shoppingItemJSON   `json:"pantry"`
	Extras      []extraJSON          `json:"extras"`
	ExportText  string               `json:"exportText"`
	ShortcutURL string               `json:"shortcutUrl"`
}

func toShoppingListJSON(list recipe.ShoppingList, shortcutName string) shoppingListJSON {
	out := shoppingListJSON{
		Recipes:     make([]shoppingRecipeJSON, 0, len(list.Recipes)),
		ToBuy:       toItemsJSON(list.ToBuy),
		Pantry:      toItemsJSON(list.Pantry),
		Extras:      make([]extraJSON, 0, len(list.Extras)),
		ExportText:  list.ExportText,
		ShortcutURL: recipe.ShortcutURL(shortcutName, list.ExportText),
	}
	for _, r := range list.Recipes {
		out.Recipes = append(out.Recipes, shoppingRecipeJSON{RecipeID: r.RecipeID, Title: r.Title, Servings: r.Servings})
	}
	for _, e := range list.Extras {
		out.Extras = append(out.Extras, extraJSON{ID: e.ID, Label: e.Label})
	}
	return out
}

func toItemsJSON(items []recipe.ShoppingItem) []shoppingItemJSON {
	out := make([]shoppingItemJSON, 0, len(items))
	for _, it := range items {
		out = append(out, shoppingItemJSON{
			IngredientID: it.IngredientID, Name: it.Name, Pantry: it.Pantry, Display: it.Display, Checked: it.Checked,
		})
	}
	return out
}

// writeShoppingList answers with the list computed from the stored selection. Every
// shopping route ends here, writes included.
func (h *handler) writeShoppingList(w http.ResponseWriter, r *http.Request) {
	sel, err := h.cfg.Store.Selection(r.Context())
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toShoppingListJSON(recipe.BuildShoppingList(sel), h.cfg.ShortcutName))
}

func (h *handler) getShoppingList(w http.ResponseWriter, r *http.Request) {
	h.writeShoppingList(w, r)
}

// selectRecipe adds a recipe or changes its servings. Without servings (empty body, {} or
// null) the recipe's own servings are used.
func (h *handler) selectRecipe(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req struct {
		Servings *int `json:"servings"`
	}
	if r.ContentLength != 0 && !decodeJSON(w, r, &req, maxBody) {
		return
	}
	if s := req.Servings; s != nil && (*s < recipe.MinServings || *s > recipe.MaxServings) {
		writeError(w, http.StatusUnprocessableEntity, "invalid_servings", msgInvalidServes)
		return
	}
	if err := h.cfg.Store.SelectRecipe(r.Context(), id, req.Servings); err != nil {
		h.writeShoppingError(w, r, err, msgRecipeGone)
		return
	}
	h.writeShoppingList(w, r)
}

func (h *handler) unselectRecipe(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.cfg.Store.UnselectRecipe(r.Context(), id); err != nil {
		h.writeShoppingError(w, r, err, msgRecipeNotSelected)
		return
	}
	h.writeShoppingList(w, r)
}

func (h *handler) setChoice(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	// A pointer tells a missing field from false.
	var req struct {
		Checked *bool `json:"checked"`
	}
	if !decodeJSON(w, r, &req, maxBody) {
		return
	}
	if req.Checked == nil {
		writeError(w, http.StatusUnprocessableEntity, "invalid_choice", msgChoiceMissing)
		return
	}
	if err := h.cfg.Store.SetChoice(r.Context(), id, *req.Checked); err != nil {
		h.writeShoppingError(w, r, err, msgItemNotInList)
		return
	}
	h.writeShoppingList(w, r)
}

func (h *handler) addExtra(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Label string `json:"label"`
	}
	if !decodeJSON(w, r, &req, maxBody) {
		return
	}
	label, err := recipe.ExtraLabel(req.Label)
	if err == nil {
		err = h.cfg.Store.AddExtra(r.Context(), label)
	}
	if err != nil {
		h.writeShoppingError(w, r, err, "")
		return
	}
	h.writeShoppingList(w, r)
}

func (h *handler) deleteExtra(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.cfg.Store.DeleteExtra(r.Context(), id); err != nil {
		h.writeShoppingError(w, r, err, msgExtraGone)
		return
	}
	h.writeShoppingList(w, r)
}

// clearSelection is « Nouvelle liste »: it empties recipes, choices and free items.
func (h *handler) clearSelection(w http.ResponseWriter, r *http.Request) {
	if err := h.cfg.Store.ClearSelection(r.Context()); err != nil {
		h.internalError(w, r, err)
		return
	}
	h.writeShoppingList(w, r)
}

// writeShoppingError maps an error of the shopping routes to its HTTP answer;
// notFound is the message of a 404.
func (h *handler) writeShoppingError(w http.ResponseWriter, r *http.Request, err error, notFound string) {
	var ve *recipe.ValidationError
	switch {
	case errors.As(err, &ve):
		writeError(w, http.StatusUnprocessableEntity, "invalid_extra", ve.Message)
	case errors.Is(err, recipe.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", notFound)
	default:
		h.internalError(w, r, err)
	}
}
