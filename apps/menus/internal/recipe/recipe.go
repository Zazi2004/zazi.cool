package recipe

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"unicode/utf8"
)

// Limits of a recipe (spec §4).
const (
	MaxTitle       = 120
	MinServings    = 1
	MaxServings    = 50
	MaxLines       = 60
	MaxNote        = 80
	MaxSteps       = 40
	MaxStep        = 2000
	MaxTags        = 10
	MaxTag         = 30
	MaxQuantity    = 100000
	MaxMacro       = 10000
	quantityDigits = 3 // decimals allowed in a quantity
	macroDigits    = 1 // decimals allowed in a macro
)

// ErrTitleTaken: another recipe has the same title up to case, accents and spaces.
var ErrTitleTaken = errors.New("title taken")

// MsgPhotoNotFound is the validation message of a photoId that names no stored photo.
const MsgPhotoNotFound = "Cette photo n'existe pas."

// Macros are the optional nutrition values of one serving; nil = not given.
type Macros struct {
	Kcal    *float64
	Protein *float64
	Carbs   *float64
	Fat     *float64
}

// Summary is a recipe as listed in the grid.
type Summary struct {
	ID       int64
	Title    string
	Servings int
	Tags     []string
	PhotoID  *int64
}

// Line is an ingredient line of a stored recipe. Quantity and Unit are both nil when
// the line has no quantity.
type Line struct {
	IngredientID int64
	Name         string
	Pantry       bool
	Quantity     *float64
	Unit         *Unit
	Note         string
}

// Recipe is a whole stored recipe.
type Recipe struct {
	Summary
	Ingredients []Line
	Steps       []string
	Macros      Macros
}

// LineInput is an ingredient line as sent by the form.
type LineInput struct {
	IngredientID int64
	Quantity     *float64
	Unit         *Unit
	Note         string
}

// Input is a recipe as sent by the form, for a creation or a full replacement.
type Input struct {
	Title       string
	Servings    int
	Tags        []string
	PhotoID     *int64
	Ingredients []LineInput
	Steps       []string
	Macros      Macros
}

// Validate checks the rules of spec §4 and returns the input to store: title, tags,
// notes and steps trimmed, inner runs of spaces of the title and tags reduced to one,
// tags deduplicated by key (the first spelling wins). The error is a *ValidationError
// whose message is shown as is.
func (in Input) Validate() (Input, error) {
	out := in
	out.Title = normalizeSpaces(in.Title)
	switch n := utf8.RuneCountInString(out.Title); {
	case n == 0:
		return Input{}, invalid("Donne un titre à la recette.")
	case n > MaxTitle:
		return Input{}, invalid("Le titre fait au plus %d caractères.", MaxTitle)
	}
	if in.Servings < MinServings || in.Servings > MaxServings {
		return Input{}, invalid("Le nombre de portions va de %d à %d.", MinServings, MaxServings)
	}
	if in.PhotoID != nil && *in.PhotoID < 1 {
		// Ids start at 1. Whether the photo exists is checked by the store (foreign key).
		return Input{}, invalid(MsgPhotoNotFound)
	}

	var err error
	if out.Ingredients, err = validateLines(in.Ingredients); err != nil {
		return Input{}, err
	}
	if out.Steps, err = validateSteps(in.Steps); err != nil {
		return Input{}, err
	}
	if out.Tags, err = validateTags(in.Tags); err != nil {
		return Input{}, err
	}
	if err := validateMacros(in.Macros); err != nil {
		return Input{}, err
	}
	return out, nil
}

func validateLines(lines []LineInput) ([]LineInput, error) {
	if len(lines) > MaxLines {
		return nil, invalid("Une recette a au plus %d ingrédients.", MaxLines)
	}
	out := make([]LineInput, 0, len(lines))
	for i, l := range lines {
		n := i + 1 // lines are numbered from 1 in the messages
		if l.IngredientID < 1 {
			return nil, invalid("Ligne %d : choisis un ingrédient.", n)
		}
		if (l.Quantity == nil) != (l.Unit == nil) {
			return nil, invalid("Ligne %d : une quantité va avec une unité.", n)
		}
		if l.Quantity != nil {
			q := *l.Quantity
			if q <= 0 || q > MaxQuantity || !hasAtMostDecimals(q, quantityDigits) {
				return nil, invalid("Ligne %d : la quantité doit être positive, au plus %d, avec %d décimales au plus.",
					n, MaxQuantity, quantityDigits)
			}
			if !l.Unit.Valid() {
				return nil, invalid("Ligne %d : unité inconnue.", n)
			}
		}
		l.Note = strings.TrimSpace(l.Note)
		if utf8.RuneCountInString(l.Note) > MaxNote {
			return nil, invalid("Ligne %d : la note fait au plus %d caractères.", n, MaxNote)
		}
		out = append(out, l)
	}
	return out, nil
}

func validateSteps(steps []string) ([]string, error) {
	if len(steps) > MaxSteps {
		return nil, invalid("Une recette a au plus %d étapes.", MaxSteps)
	}
	out := make([]string, 0, len(steps))
	for i, s := range steps {
		s = strings.TrimSpace(s)
		if n := utf8.RuneCountInString(s); n == 0 || n > MaxStep {
			return nil, invalid("L'étape %d doit faire de 1 à %d caractères.", i+1, MaxStep)
		}
		out = append(out, s)
	}
	return out, nil
}

func validateTags(tags []string) ([]string, error) {
	out := make([]string, 0, len(tags))
	seen := make(map[string]bool, len(tags))
	for _, t := range tags {
		t = normalizeSpaces(t)
		if n := utf8.RuneCountInString(t); n == 0 || n > MaxTag {
			return nil, invalid("Une étiquette fait de 1 à %d caractères.", MaxTag)
		}
		if k := Key(t); !seen[k] {
			seen[k] = true
			out = append(out, t)
		}
	}
	// Counted after deduplication: « Rapide » and « rapide » are one tag.
	if len(out) > MaxTags {
		return nil, invalid("Une recette a au plus %d étiquettes.", MaxTags)
	}
	return out, nil
}

func validateMacros(m Macros) error {
	for _, v := range []*float64{m.Kcal, m.Protein, m.Carbs, m.Fat} {
		if v != nil && (*v < 0 || *v > MaxMacro || !hasAtMostDecimals(*v, macroDigits)) {
			return invalid("Les macros sont positives ou nulles, au plus %d, avec %d décimale au plus.",
				MaxMacro, macroDigits)
		}
	}
	return nil
}

// hasAtMostDecimals reports whether x has at most n decimals, allowing for the float
// error of a decimal number read from JSON (0.1 is not exactly 0.1 in binary).
func hasAtMostDecimals(x float64, n int) bool {
	scaled := x * math.Pow10(n)
	return math.Abs(scaled-math.Round(scaled)) < 1e-6
}

func normalizeSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func invalid(format string, args ...any) error {
	return &ValidationError{Message: fmt.Sprintf(format, args...)}
}
