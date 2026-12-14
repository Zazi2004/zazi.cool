package recipe

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func ptr[T any](v T) *T { return &v }

// validInput is a recipe that passes every rule; each test case breaks one.
func validInput() Input {
	return Input{
		Title:    "Curry de lentilles",
		Servings: 4,
		Tags:     []string{"végé"},
		Ingredients: []LineInput{
			{IngredientID: 1, Quantity: ptr(200.0), Unit: ptr(Gram)},
			{IngredientID: 2, Note: "à volonté"},
		},
		Steps:  []string{"Rincer les lentilles."},
		Macros: Macros{Kcal: ptr(450.0)},
	}
}

func TestValidateRejects(t *testing.T) {
	tests := []struct {
		name   string
		change func(in *Input)
	}{
		{"empty title", func(in *Input) { in.Title = "  " }},
		{"title of 121 characters", func(in *Input) { in.Title = strings.Repeat("é", 121) }},
		{"0 servings", func(in *Input) { in.Servings = 0 }},
		{"51 servings", func(in *Input) { in.Servings = 51 }},
		{"photo id 0", func(in *Input) { in.PhotoID = ptr(int64(0)) }},
		{"negative photo id", func(in *Input) { in.PhotoID = ptr(int64(-3)) }},
		{"61 lines", func(in *Input) {
			in.Ingredients = slices.Repeat([]LineInput{{IngredientID: 1}}, 61)
		}},
		{"line without ingredient", func(in *Input) { in.Ingredients[0].IngredientID = 0 }},
		{"quantity without unit", func(in *Input) { in.Ingredients[0].Unit = nil }},
		{"unit without quantity", func(in *Input) { in.Ingredients[1].Unit = ptr(Gram) }},
		{"zero quantity", func(in *Input) { in.Ingredients[0].Quantity = ptr(0.0) }},
		{"negative quantity", func(in *Input) { in.Ingredients[0].Quantity = ptr(-1.0) }},
		{"quantity above 100 000", func(in *Input) { in.Ingredients[0].Quantity = ptr(100000.5) }},
		{"quantity with 4 decimals", func(in *Input) { in.Ingredients[0].Quantity = ptr(0.1234) }},
		{"unknown unit", func(in *Input) { in.Ingredients[0].Unit = ptr(Unit("cup")) }},
		{"note of 81 characters", func(in *Input) { in.Ingredients[1].Note = strings.Repeat("a", 81) }},
		{"41 steps", func(in *Input) { in.Steps = slices.Repeat([]string{"Mélanger."}, 41) }},
		{"empty step", func(in *Input) { in.Steps = []string{"Mélanger.", " \n "} }},
		{"step of 2 001 characters", func(in *Input) { in.Steps = []string{strings.Repeat("a", 2001)} }},
		{"empty tag", func(in *Input) { in.Tags = []string{" "} }},
		{"tag of 31 characters", func(in *Input) { in.Tags = []string{strings.Repeat("a", 31)} }},
		{"11 tags", func(in *Input) {
			in.Tags = nil
			for i := range 11 {
				in.Tags = append(in.Tags, string(rune('a'+i)))
			}
		}},
		{"negative macro", func(in *Input) { in.Macros.Fat = ptr(-0.1) }},
		{"macro above 10 000", func(in *Input) { in.Macros.Kcal = ptr(10000.1) }},
		{"macro with 2 decimals", func(in *Input) { in.Macros.Protein = ptr(12.25) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := validInput()
			tt.change(&in)
			_, err := in.Validate()
			var ve *ValidationError
			if !errors.As(err, &ve) || ve.Message == "" {
				t.Errorf("Validate() = %v, want a *ValidationError with a message", err)
			}
		})
	}
}

func TestValidateAccepts(t *testing.T) {
	tests := []struct {
		name   string
		change func(in *Input)
	}{
		{"as is", func(*Input) {}},
		{"no line, step, tag or macro", func(in *Input) {
			in.Ingredients, in.Steps, in.Tags, in.Macros = nil, nil, nil, Macros{}
		}},
		{"limits reached", func(in *Input) {
			in.Title = strings.Repeat("é", 120)
			in.Servings = 50
			in.Ingredients = slices.Repeat([]LineInput{{IngredientID: 1, Note: strings.Repeat("a", 80)}}, 60)
			in.Steps = slices.Repeat([]string{strings.Repeat("é", 2000)}, 40)
			in.Tags = []string{strings.Repeat("a", 30), "b", "c", "d", "e", "f", "g", "h", "i", "j"}
			in.Macros = Macros{Kcal: ptr(10000.0), Protein: ptr(0.0), Carbs: ptr(0.1), Fat: ptr(9999.9)}
		}},
		{"quantity with 3 decimals", func(in *Input) { in.Ingredients[0].Quantity = ptr(0.125) }},
		{"quantity of 100 000", func(in *Input) { in.Ingredients[0].Quantity = ptr(100000.0) }},
		{"decimal that is not exact in binary", func(in *Input) { in.Ingredients[0].Quantity = ptr(0.3) }},
		{"one servings", func(in *Input) { in.Servings = 1 }},
		// Whether photo 7 exists is for the store to say (foreign key).
		{"photo", func(in *Input) { in.PhotoID = ptr(int64(7)) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := validInput()
			tt.change(&in)
			if _, err := in.Validate(); err != nil {
				t.Errorf("Validate() = %v, want nil", err)
			}
		})
	}
}

func TestValidateNormalizes(t *testing.T) {
	in := validInput()
	in.Title = "  Curry   de lentilles "
	in.Tags = []string{" Rapide ", "végé", "rapide", "VEGE", "  dîner   du soir "}
	in.Steps = []string{"  Rincer.\n"}
	in.Ingredients[1].Note = "  émincé  "

	got, err := in.Validate()
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Curry de lentilles" {
		t.Errorf("title = %q", got.Title)
	}
	if want := []string{"Rapide", "végé", "dîner du soir"}; !slices.Equal(got.Tags, want) {
		t.Errorf("tags = %q, want %q", got.Tags, want)
	}
	if got.Steps[0] != "Rincer." || got.Ingredients[1].Note != "émincé" {
		t.Errorf("step = %q, note = %q", got.Steps[0], got.Ingredients[1].Note)
	}
	// Validate works on a copy: the caller's input is left as is.
	if in.Title != "  Curry   de lentilles " {
		t.Errorf("input changed: %q", in.Title)
	}
}

// The tag limit counts the tags left after deduplication.
func TestValidateCountsTagsAfterDeduplication(t *testing.T) {
	in := validInput()
	in.Tags = slices.Repeat([]string{"rapide", "Rapide"}, 6)
	got, err := in.Validate()
	if err != nil || len(got.Tags) != 1 {
		t.Errorf("Validate() = %q, %v; want one tag", got.Tags, err)
	}
}
