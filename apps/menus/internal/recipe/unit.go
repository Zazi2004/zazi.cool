package recipe

// Unit is the code of a quantity unit, as stored and sent in JSON (spec §4).
type Unit string

const (
	Gram       Unit = "g"
	Kilogram   Unit = "kg"
	Milliliter Unit = "ml"
	Centiliter Unit = "cl"
	Liter      Unit = "l"
	Piece      Unit = "piece"
	Tablespoon Unit = "tbsp"
	Teaspoon   Unit = "tsp"
	Pinch      Unit = "pinch"
)

// Family groups the units whose quantities can be added up. The constants are declared
// in display order: a shopping item joins its families in this order.
type Family int

const (
	FamilyMass Family = iota
	FamilyVolume
	FamilyPiece
	FamilyTablespoon
	FamilyTeaspoon
	FamilyPinch

	familyCount // number of families, to size arrays indexed by Family
)

// unitInfo describes a unit: its French labels, its family and its factor, the number of
// base units (g or ml) it holds. Units outside mass and volume have a factor of 1.
type unitInfo struct {
	singular string
	plural   string
	family   Family
	factor   int64
}

var units = map[Unit]unitInfo{
	Gram:       {"g", "g", FamilyMass, 1},
	Kilogram:   {"kg", "kg", FamilyMass, 1000},
	Milliliter: {"ml", "ml", FamilyVolume, 1},
	Centiliter: {"cl", "cl", FamilyVolume, 10},
	Liter:      {"l", "l", FamilyVolume, 1000},
	Piece:      {"pièce", "pièces", FamilyPiece, 1},
	Tablespoon: {"c. à soupe", "c. à soupe", FamilyTablespoon, 1},
	Teaspoon:   {"c. à café", "c. à café", FamilyTeaspoon, 1},
	Pinch:      {"pincée", "pincées", FamilyPinch, 1},
}

// Units lists every unit, in the order of the spec's table.
func Units() []Unit {
	return []Unit{Gram, Kilogram, Milliliter, Centiliter, Liter, Piece, Tablespoon, Teaspoon, Pinch}
}

// Valid reports whether u is one of the units of the closed list.
func (u Unit) Valid() bool {
	_, ok := units[u]
	return ok
}

// Family returns the family of a valid unit.
func (u Unit) Family() Family {
	return units[u].family
}

// label returns the French label of a valid unit, plural from 2 ("2 pièces").
func (u Unit) label(plural bool) string {
	if plural {
		return units[u].plural
	}
	return units[u].singular
}

// metric reports whether the family is measured in g or ml (mass or volume).
func (f Family) metric() bool {
	return f == FamilyMass || f == FamilyVolume
}

// baseUnit returns g for mass and ml for volume.
func (f Family) baseUnit() Unit {
	if f == FamilyMass {
		return Gram
	}
	return Milliliter
}

// bigUnit returns kg for mass and l for volume, used from 1 000 g or ml.
func (f Family) bigUnit() Unit {
	if f == FamilyMass {
		return Kilogram
	}
	return Liter
}
