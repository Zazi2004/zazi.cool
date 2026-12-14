package recipe

import "testing"

// amount builds an Amount: quantity in unit, for a recipe of base servings, taken for
// servings.
func amount(q float64, u Unit, base, servings int) Amount {
	return Amount{Quantity: q, Unit: u, BaseServings: base, Servings: servings}
}

// same returns an amount taken at its base servings (factor 1).
func same(q float64, u Unit) Amount { return amount(q, u, 1, 1) }

func TestFormatLine(t *testing.T) {
	tests := []struct {
		name string
		in   Amount
		want string
	}{
		// CA8: the curry (4 servings) shown for 6.
		{"CA8 lentils", amount(200, Gram, 4, 6), "300 g"},
		{"CA8 onion", amount(1, Piece, 4, 6), "2 pièces"},
		{"CA8 curry", amount(1, Tablespoon, 4, 6), "1,5 c. à soupe"},

		// Scaled: the entered unit is kept, the value rounded in g or ml.
		{"CA10 coconut milk ×1.5", amount(40, Centiliter, 2, 3), "60 cl"},
		{"cl with a decimal", amount(33, Centiliter, 2, 3), "49,5 cl"},
		{"cl from a whole ml", amount(22, Centiliter, 2, 3), "33 cl"},
		{"kg below 1000 g", amount(0.125, Kilogram, 1, 2), "0,25 kg"},
		{"kg from 1000 g", amount(0.6, Kilogram, 2, 4), "1,2 kg"},
		{"g to kg", amount(600, Gram, 2, 4), "1,2 kg"},
		{"l from 1000 ml", amount(75, Centiliter, 1, 2), "1,5 l"},
		{"half piece doubled", amount(0.5, Piece, 2, 4), "1 pièce"},
		{"half piece up", amount(0.5, Piece, 4, 6), "1 pièce"},
		{"teaspoon 0.4 × 2", amount(0.4, Teaspoon, 1, 2), "1 c. à café"},
		{"pinch scaled", amount(1, Pinch, 2, 4), "2 pincées"},
		{"pinch halves", amount(1, Pinch, 2, 3), "1,5 pincée"},
		{"mass never 0", amount(1, Gram, 50, 1), "1 g"},

		// At the base servings: the stored value, without rounding.
		{"base 12 g", same(12, Gram), "12 g"},
		{"base half onion", same(0.5, Piece), "0,5 pièce"},
		{"base 40 cl", same(40, Centiliter), "40 cl"},
		{"base 0.4 tsp", same(0.4, Teaspoon), "0,4 c. à café"},
		{"base 12.5 g", same(12.5, Gram), "12,5 g"},
		{"base 237 g", same(237, Gram), "237 g"},
		{"base 1500 g", same(1500, Gram), "1,5 kg"},
		{"base 1250 g", same(1250, Gram), "1,25 kg"},
		{"base 1000 ml", same(1000, Milliliter), "1 l"},
		{"base 1234.567 g", same(1234.567, Gram), "1,234567 kg"},
		{"base 150 cl", same(150, Centiliter), "1,5 l"},
		{"base 0.5 kg", same(0.5, Kilogram), "0,5 kg"},
		{"base 2 kg", same(2, Kilogram), "2 kg"},
		{"base 2 pieces", same(2, Piece), "2 pièces"},
		{"base 1.5 pinch", same(1.5, Pinch), "1,5 pincée"},
		{"base 2 tbsp", same(2, Tablespoon), "2 c. à soupe"},
		{"base 4 servings", amount(200, Gram, 4, 4), "200 g"},

		// Lines that add nothing.
		{"no quantity", Amount{Unit: "", BaseServings: 2, Servings: 4}, ""},
		{"unknown unit", amount(1, "cup", 1, 1), ""},
		{"no servings", amount(1, Gram, 0, 2), ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := FormatLine(tc.in); got != tc.want {
				t.Errorf("FormatLine(%+v) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestAggregate(t *testing.T) {
	tests := []struct {
		name string
		in   []Amount
		want string
	}{
		// CA9, the computation only: curry (4) and cantonese rice (2), both for 4.
		{"CA9 onion", []Amount{amount(1, Piece, 4, 4), amount(1, Piece, 2, 4)}, "3 pièces"},
		{"CA9 rice", []Amount{amount(150, Gram, 2, 4)}, "300 g"},
		{"CA9 lentils", []Amount{amount(200, Gram, 4, 4)}, "200 g"},
		{"CA9 salt", []Amount{{BaseServings: 2, Servings: 4}}, ""},

		// CA10, one case per sentence.
		{"CA10 onion pieces and grams", []Amount{same(2, Piece), same(100, Gram)}, "100 g + 2 pièces"},
		{"CA10 flour", []Amount{same(600, Gram), same(700, Gram)}, "1,3 kg"},
		{"CA10 yeast", []Amount{same(3, Gram)}, "3 g"},
		{"CA10 butter", []Amount{amount(25, Gram, 2, 1)}, "13 g"},
		{"CA10 coconut milk ×1.5", []Amount{amount(40, Centiliter, 2, 3)}, "60 cl"},
		{"CA10 cl and ml", []Amount{same(40, Centiliter), same(200, Milliliter)}, "600 ml"},

		// Rounding of mass and volume, in g or ml.
		{"0.3 g", []Amount{same(0.3, Gram)}, "1 g"},
		{"12.5 g", []Amount{same(12.5, Gram)}, "13 g"},
		{"12.5 g from a product", []Amount{amount(25, Gram, 2, 1)}, "13 g"},
		{"99.4 g", []Amount{same(99.4, Gram)}, "99 g"},
		{"99.5 g", []Amount{same(99.5, Gram)}, "100 g"},
		{"99.6 g", []Amount{same(99.6, Gram)}, "100 g"},
		{"100 g", []Amount{same(100, Gram)}, "100 g"},
		{"102.4 g", []Amount{same(102.4, Gram)}, "100 g"},
		{"102.5 g", []Amount{same(102.5, Gram)}, "105 g"},
		{"237 g", []Amount{same(237, Gram)}, "235 g"},
		{"237.5 g", []Amount{same(237.5, Gram)}, "240 g"},
		{"998 g", []Amount{same(998, Gram)}, "1 kg"},
		{"1000 g", []Amount{same(1000, Gram)}, "1 kg"},
		{"1049 g", []Amount{same(1049, Gram)}, "1,1 kg"},
		{"1250 g", []Amount{same(1250, Gram)}, "1,3 kg"},
		{"1500 ml", []Amount{same(1500, Milliliter)}, "1,5 l"},
		{"0.1 + 0.2 kg", []Amount{same(0.1, Kilogram), same(0.2, Kilogram)}, "0,3 kg"},

		// Displayed unit: common unit, base unit when mixed, kg or l from 1000.
		{"cl + cl", []Amount{same(40, Centiliter), same(40, Centiliter)}, "80 cl"},
		{"cl + cl to l", []Amount{same(60, Centiliter), same(60, Centiliter)}, "1,2 l"},
		{"kg + g", []Amount{same(0.2, Kilogram), same(150, Gram)}, "350 g"},
		{"l + ml", []Amount{same(1, Liter), same(250, Milliliter)}, "1,3 l"},

		// Pieces, spoons and pinches.
		{"1.5 pieces", []Amount{same(1.5, Piece)}, "2 pièces"},
		{"1 piece", []Amount{same(1, Piece)}, "1 pièce"},
		{"3 × 1/3 piece", []Amount{amount(1, Piece, 3, 1), amount(1, Piece, 3, 1), amount(1, Piece, 3, 1)}, "1 pièce"},
		{"teaspoon 0.4 × 2", []Amount{amount(0.4, Teaspoon, 1, 2)}, "1 c. à café"},
		{"tablespoon 1.2", []Amount{same(1.2, Tablespoon)}, "1,5 c. à soupe"},
		{"tablespoon 1.5", []Amount{same(1.5, Tablespoon)}, "1,5 c. à soupe"},
		{"teaspoon 0.1", []Amount{same(0.1, Teaspoon)}, "0,5 c. à café"},
		{"pinch 1", []Amount{same(1, Pinch)}, "1 pincée"},
		{"pinch 2", []Amount{same(2, Pinch)}, "2 pincées"},
		{"pinch 1.5", []Amount{same(1.5, Pinch)}, "1,5 pincée"},

		// Families in the fixed order, whatever the order of the lines.
		{"all families", []Amount{
			same(1, Pinch), same(1, Teaspoon), same(2, Tablespoon),
			same(3, Piece), same(20, Centiliter), same(100, Gram),
		}, "100 g + 20 cl + 3 pièces + 2 c. à soupe + 1 c. à café + 1 pincée"},

		// Lines without quantity add nothing.
		{"with a line without quantity", []Amount{same(100, Gram), {BaseServings: 1, Servings: 1}}, "100 g"},
		{"no line has a quantity", []Amount{{BaseServings: 1, Servings: 1}, {BaseServings: 2, Servings: 2}}, ""},
		{"no line", nil, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Aggregate(tc.in); got != tc.want {
				t.Errorf("Aggregate(%+v) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestUnits(t *testing.T) {
	for _, u := range Units() {
		if !u.Valid() {
			t.Errorf("%q not valid", u)
		}
	}
	if len(Units()) != len(units) {
		t.Errorf("Units() has %d units, the table %d", len(Units()), len(units))
	}
	for _, u := range []Unit{"", "cup", "G", "pièce"} {
		if u.Valid() {
			t.Errorf("%q valid, want invalid", u)
		}
	}
	families := map[Unit]Family{
		Gram: FamilyMass, Kilogram: FamilyMass,
		Milliliter: FamilyVolume, Centiliter: FamilyVolume, Liter: FamilyVolume,
		Piece: FamilyPiece, Tablespoon: FamilyTablespoon, Teaspoon: FamilyTeaspoon, Pinch: FamilyPinch,
	}
	for u, want := range families {
		if got := u.Family(); got != want {
			t.Errorf("%q.Family() = %d, want %d", u, got, want)
		}
	}
}

func TestFormatDecimal(t *testing.T) {
	tests := []struct {
		n, div int64
		want   string
	}{
		{125, 100, "1,25"},
		{10, 10, "1"},
		{5, 10, "0,5"},
		{5, 1000, "0,005"},
		{1500, 1000, "1,5"},
		{300, 1, "300"},
	}
	for _, tc := range tests {
		if got := formatDecimal(tc.n, tc.div); got != tc.want {
			t.Errorf("formatDecimal(%d, %d) = %q, want %q", tc.n, tc.div, got, tc.want)
		}
	}
}
