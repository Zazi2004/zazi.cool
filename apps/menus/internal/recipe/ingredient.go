package recipe

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// MaxIngredientName is the longest ingredient name, in characters (code points).
const MaxIngredientName = 60

// Ingredient is an entry of the ingredient catalogue (spec §4).
type Ingredient struct {
	ID     int64
	Name   string
	Pantry bool
	// UsedBy is the number of distinct recipes that use the ingredient.
	UsedBy int
}

// IngredientPatch holds the fields of a partial update: a nil field is left as is.
type IngredientPatch struct {
	Name   *string
	Pantry *bool
}

var (
	// ErrNotFound: no ingredient has this id.
	ErrNotFound = errors.New("not found")
	// ErrNameTaken: another ingredient has the same key (same name up to case, accents
	// and spaces).
	ErrNameTaken = errors.New("name taken")
	// ErrInUse: the ingredient is used by at least one recipe and cannot be deleted.
	ErrInUse = errors.New("ingredient in use")
)

// ValidationError is an invalid input; Message is shown to the user as is.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

// IngredientName returns the name to store: leading and trailing spaces removed, inner
// runs of spaces reduced to one. The case is kept as typed. The result must have 1 to
// MaxIngredientName characters.
func IngredientName(raw string) (string, error) {
	name := strings.Join(strings.Fields(raw), " ")
	switch n := utf8.RuneCountInString(name); {
	case n == 0:
		return "", &ValidationError{Message: "Le nom de l'ingrédient est obligatoire."}
	case n > MaxIngredientName:
		return "", &ValidationError{Message: "Le nom de l'ingrédient fait au plus 60 caractères."}
	}
	return name, nil
}
