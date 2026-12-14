// Package recipe holds the business rules of Menus as pure functions: the comparison
// key of names, units, and the scaling, adding up, rounding and French formatting of
// ingredient quantities (spec §4). It knows nothing of HTTP or SQL.
package recipe

import "strings"

// foldTable maps each lowercase French accented letter and ligature to its plain form.
// Key lowercases first, so uppercase letters (É, À, Œ…) need no entry of their own.
var foldTable = map[rune]string{
	'à': "a", 'â': "a", 'ä': "a",
	'ç': "c",
	'é': "e", 'è': "e", 'ê': "e", 'ë': "e",
	'î': "i", 'ï': "i",
	'ô': "o", 'ö': "o",
	'ù': "u", 'û': "u", 'ü': "u",
	'ÿ': "y",
	'œ': "oe", 'æ': "ae",
}

// Key returns the comparison key of a name (ingredient, recipe title, tag): lowercase,
// French accents and ligatures removed, spaces trimmed and runs of spaces collapsed to
// one. Two names with the same key are the same name ("Crème  brûlée" = "creme brulee").
func Key(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		if plain, ok := foldTable[r]; ok {
			b.WriteString(plain)
		} else {
			b.WriteRune(r)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}
