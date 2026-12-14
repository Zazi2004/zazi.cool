package server

import (
	"errors"
	"net/http"
	"strconv"

	"zazi.cool/menus/internal/recipe"
)

// ingredientJSON is the Ingredient of the spec (§7). Its field names are the contract
// with the front: the golden files check them against the TypeScript types.
type ingredientJSON struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Pantry bool   `json:"pantry"`
	UsedBy int    `json:"usedBy"`
}

func toIngredientJSON(in recipe.Ingredient) ingredientJSON {
	return ingredientJSON{ID: in.ID, Name: in.Name, Pantry: in.Pantry, UsedBy: in.UsedBy}
}

// ingredientExistsJSON is the 409 answer of POST /api/ingredients: the error format of
// the spec plus the existing ingredient, which the front selects instead (CA6).
type ingredientExistsJSON struct {
	Error      string         `json:"error"`
	Message    string         `json:"message"`
	Ingredient ingredientJSON `json:"ingredient"`
}

const (
	msgIngredientExists = "Un ingrédient porte déjà ce nom."
	msgIngredientInUse  = "Cet ingrédient est utilisé par une recette."
	msgIngredientGone   = "Cet ingrédient n'existe pas."
)

func (h *handler) listIngredients(w http.ResponseWriter, r *http.Request) {
	list, err := h.cfg.Store.ListIngredients(r.Context())
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	// Never nil: an empty catalogue must be [] in JSON, not null.
	out := make([]ingredientJSON, 0, len(list))
	for _, in := range list {
		out = append(out, toIngredientJSON(in))
	}
	writeJSON(w, http.StatusOK, out)
}

// ingredientInputJSON is the body of POST /api/ingredients.
type ingredientInputJSON struct {
	Name   string `json:"name"`
	Pantry bool   `json:"pantry"`
}

func (h *handler) createIngredient(w http.ResponseWriter, r *http.Request) {
	var req ingredientInputJSON
	if !decodeJSON(w, r, &req, maxBody) {
		return
	}
	name, err := recipe.IngredientName(req.Name)
	if err != nil {
		h.writeIngredientError(w, r, err)
		return
	}
	created, err := h.cfg.Store.CreateIngredient(r.Context(), name, req.Pantry)
	if errors.Is(err, recipe.ErrNameTaken) {
		writeJSON(w, http.StatusConflict, ingredientExistsJSON{
			Error: "ingredient_exists", Message: msgIngredientExists, Ingredient: toIngredientJSON(created),
		})
		return
	}
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toIngredientJSON(created))
}

// ingredientPatchJSON is the body of PATCH /api/ingredients/{id}: a pointer stays nil
// when its field is absent from the JSON, and an absent field keeps its value.
type ingredientPatchJSON struct {
	Name   *string `json:"name"`
	Pantry *bool   `json:"pantry"`
}

func (h *handler) updateIngredient(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req ingredientPatchJSON
	if !decodeJSON(w, r, &req, maxBody) {
		return
	}
	patch := recipe.IngredientPatch{Pantry: req.Pantry}
	if req.Name != nil {
		name, err := recipe.IngredientName(*req.Name)
		if err != nil {
			h.writeIngredientError(w, r, err)
			return
		}
		patch.Name = &name
	}
	updated, err := h.cfg.Store.UpdateIngredient(r.Context(), id, patch)
	if err != nil {
		h.writeIngredientError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toIngredientJSON(updated))
}

func (h *handler) deleteIngredient(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.cfg.Store.DeleteIngredient(r.Context(), id); err != nil {
		h.writeIngredientError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// writeIngredientError maps an error of the validation or of the store to its HTTP
// answer.
func (h *handler) writeIngredientError(w http.ResponseWriter, r *http.Request, err error) {
	var ve *recipe.ValidationError
	switch {
	case errors.As(err, &ve):
		writeError(w, http.StatusUnprocessableEntity, "invalid_ingredient", ve.Message)
	case errors.Is(err, recipe.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", msgIngredientGone)
	case errors.Is(err, recipe.ErrNameTaken):
		writeError(w, http.StatusConflict, "ingredient_exists", msgIngredientExists)
	case errors.Is(err, recipe.ErrInUse):
		writeError(w, http.StatusConflict, "ingredient_in_use", msgIngredientInUse)
	default:
		h.internalError(w, r, err)
	}
}

// pathID reads the {id} of the path; it answers 404 itself when it is not a positive
// number.
func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		apiNotFound(w, r)
		return 0, false
	}
	return id, true
}
