package server

import (
	"errors"
	"net/http"
	"strconv"

	"zazi.cool/menus/internal/recipe"
)

// maxRecipeBody bounds the body of POST and PUT /api/recipes (NF4): a recipe of 40 steps
// of 2 000 characters weighs about 80 KiB, more than maxBody.
const maxRecipeBody = 256 << 10

const (
	msgTitleTaken    = "Une recette porte déjà ce titre. Choisis-en un autre."
	msgRecipeGone    = "Cette recette n'existe pas."
	msgInvalidServes = "Le nombre de portions va de 1 à 50."
)

// The JSON types of spec §7. Their field names are the contract with the front: the
// golden files check them against the TypeScript types.

type macrosJSON struct {
	Kcal    *float64 `json:"kcal"`
	Protein *float64 `json:"protein"`
	Carbs   *float64 `json:"carbs"`
	Fat     *float64 `json:"fat"`
}

type recipeSummaryJSON struct {
	ID       int64    `json:"id"`
	Title    string   `json:"title"`
	Servings int      `json:"servings"`
	Tags     []string `json:"tags"`
	PhotoID  *int64   `json:"photoId"`
}

type recipeLineJSON struct {
	IngredientID int64        `json:"ingredientId"`
	Name         string       `json:"name"`
	Pantry       bool         `json:"pantry"`
	Quantity     *float64     `json:"quantity"`
	Unit         *recipe.Unit `json:"unit"`
	Note         string       `json:"note"`
	Display      string       `json:"display"`
}

type recipeJSON struct {
	recipeSummaryJSON
	ShownServings int              `json:"shownServings"`
	Ingredients   []recipeLineJSON `json:"ingredients"`
	Steps         []string         `json:"steps"`
	Macros        macrosJSON       `json:"macros"`
}

type recipeLineInputJSON struct {
	IngredientID int64        `json:"ingredientId"`
	Quantity     *float64     `json:"quantity"`
	Unit         *recipe.Unit `json:"unit"`
	Note         string       `json:"note"`
}

type recipeInputJSON struct {
	Title       string                `json:"title"`
	Servings    int                   `json:"servings"`
	Tags        []string              `json:"tags"`
	PhotoID     *int64                `json:"photoId"`
	Ingredients []recipeLineInputJSON `json:"ingredients"`
	Steps       []string              `json:"steps"`
	Macros      macrosJSON            `json:"macros"`
}

func (in recipeInputJSON) toInput() recipe.Input {
	lines := make([]recipe.LineInput, 0, len(in.Ingredients))
	for _, l := range in.Ingredients {
		lines = append(lines, recipe.LineInput{
			IngredientID: l.IngredientID, Quantity: l.Quantity, Unit: l.Unit, Note: l.Note,
		})
	}
	m := in.Macros
	return recipe.Input{
		Title: in.Title, Servings: in.Servings, Tags: in.Tags, PhotoID: in.PhotoID,
		Ingredients: lines, Steps: in.Steps,
		Macros: recipe.Macros{Kcal: m.Kcal, Protein: m.Protein, Carbs: m.Carbs, Fat: m.Fat},
	}
}

func toSummaryJSON(s recipe.Summary) recipeSummaryJSON {
	tags := s.Tags
	if tags == nil {
		tags = []string{} // [] in JSON, never null
	}
	return recipeSummaryJSON{ID: s.ID, Title: s.Title, Servings: s.Servings, Tags: tags, PhotoID: s.PhotoID}
}

// toRecipeJSON shows the recipe for shown servings: each line keeps its stored quantity
// and gets its display, scaled and rounded by recipe.FormatLine (F5).
func toRecipeJSON(rec recipe.Recipe, shown int) recipeJSON {
	lines := make([]recipeLineJSON, 0, len(rec.Ingredients))
	for _, l := range rec.Ingredients {
		display := ""
		if l.Quantity != nil && l.Unit != nil {
			display = recipe.FormatLine(recipe.Amount{
				Quantity: *l.Quantity, Unit: *l.Unit, BaseServings: rec.Servings, Servings: shown,
			})
		}
		lines = append(lines, recipeLineJSON{
			IngredientID: l.IngredientID, Name: l.Name, Pantry: l.Pantry,
			Quantity: l.Quantity, Unit: l.Unit, Note: l.Note, Display: display,
		})
	}
	steps := rec.Steps
	if steps == nil {
		steps = []string{}
	}
	m := rec.Macros
	return recipeJSON{
		recipeSummaryJSON: toSummaryJSON(rec.Summary),
		ShownServings:     shown,
		Ingredients:       lines,
		Steps:             steps,
		Macros:            macrosJSON{Kcal: m.Kcal, Protein: m.Protein, Carbs: m.Carbs, Fat: m.Fat},
	}
}

func (h *handler) listRecipes(w http.ResponseWriter, r *http.Request) {
	list, err := h.cfg.Store.ListRecipes(r.Context())
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	out := make([]recipeSummaryJSON, 0, len(list))
	for _, s := range list {
		out = append(out, toSummaryJSON(s))
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *handler) getRecipe(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	// shown is 0 when ?servings is absent: the recipe is then shown for its own servings.
	shown := 0
	if raw := r.URL.Query().Get("servings"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < recipe.MinServings || n > recipe.MaxServings {
			writeError(w, http.StatusUnprocessableEntity, "invalid_servings", msgInvalidServes)
			return
		}
		shown = n
	}
	rec, err := h.cfg.Store.GetRecipe(r.Context(), id)
	if err != nil {
		h.writeRecipeError(w, r, err)
		return
	}
	if shown == 0 {
		shown = rec.Servings
	}
	writeJSON(w, http.StatusOK, toRecipeJSON(rec, shown))
}

func (h *handler) createRecipe(w http.ResponseWriter, r *http.Request) {
	in, ok := h.readRecipeInput(w, r)
	if !ok {
		return
	}
	rec, err := h.cfg.Store.CreateRecipe(r.Context(), in)
	if err != nil {
		h.writeRecipeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toRecipeJSON(rec, rec.Servings))
}

func (h *handler) updateRecipe(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	in, ok := h.readRecipeInput(w, r)
	if !ok {
		return
	}
	rec, err := h.cfg.Store.UpdateRecipe(r.Context(), id, in)
	if err != nil {
		h.writeRecipeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toRecipeJSON(rec, rec.Servings))
}

func (h *handler) deleteRecipe(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.cfg.Store.DeleteRecipe(r.Context(), id); err != nil {
		h.writeRecipeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// readRecipeInput decodes (up to maxRecipeBody) and validates the body of POST and PUT.
// On failure it has already answered and returns false.
func (h *handler) readRecipeInput(w http.ResponseWriter, r *http.Request) (recipe.Input, bool) {
	var req recipeInputJSON
	if !decodeJSON(w, r, &req, maxRecipeBody) {
		return recipe.Input{}, false
	}
	in, err := req.toInput().Validate()
	if err != nil {
		h.writeRecipeError(w, r, err)
		return recipe.Input{}, false
	}
	return in, true
}

// writeRecipeError maps an error of the validation or of the store to its HTTP answer.
func (h *handler) writeRecipeError(w http.ResponseWriter, r *http.Request, err error) {
	var ve *recipe.ValidationError
	switch {
	case errors.As(err, &ve):
		writeError(w, http.StatusUnprocessableEntity, "invalid_recipe", ve.Message)
	case errors.Is(err, recipe.ErrTitleTaken):
		writeError(w, http.StatusConflict, "title_taken", msgTitleTaken)
	case errors.Is(err, recipe.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", msgRecipeGone)
	default:
		h.internalError(w, r, err)
	}
}
