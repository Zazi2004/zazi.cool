package recipe

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Amount is the quantity of one ingredient line of a recipe, with the recipe's base
// servings and the servings it is shown or bought for.
type Amount struct {
	Quantity     float64 // as stored; 0 when the line has no quantity
	Unit         Unit
	BaseServings int
	Servings     int
}

// epsilon absorbs float errors before rounding: 2.0000000001 pieces is 2 pieces, and
// 12.4999999999 g coming from a multiplication is the half-way 12.5 g, rounded up.
const epsilon = 1e-9

// bigThreshold is the value in g or ml from which mass is shown in kg and volume in l.
const bigThreshold = 1000

// counts reports whether the amount adds anything: a positive quantity in a known unit,
// with valid servings. Recipes are validated before (T5); this only avoids a division
// by zero or a meaningless line.
func (a Amount) counts() bool {
	return a.Quantity > 0 && a.Unit.Valid() && a.BaseServings > 0 && a.Servings > 0
}

// scaled returns quantity × servings ÷ base servings, in the line's unit.
func (a Amount) scaled() float64 {
	return a.Quantity * float64(a.Servings) / float64(a.BaseServings)
}

// FormatLine formats one line of a recipe card, on its own and in its entered unit
// ("60 cl"). At the base servings the stored quantity is shown as is, without rounding
// ("0,5 pièce"); otherwise it is scaled and rounded like a shopping item. From 1 000 g or
// ml it is always shown in kg or l. A line without quantity gives "".
func FormatLine(a Amount) string {
	if !a.counts() {
		return ""
	}
	if a.Servings == a.BaseServings {
		return formatExact(a.Quantity, a.Unit)
	}
	return Aggregate([]Amount{a})
}

// Aggregate adds up the scaled amounts of one ingredient taken from several recipes and
// formats the total: one rounded quantity per family, joined by " + " in the fixed
// family order ("100 g + 2 pièces"). Mass and volume are added in g or ml and shown in
// the unit common to all their lines, or in g or ml when the lines mix units. Lines
// without quantity add nothing; if none has one, the result is "".
func Aggregate(amounts []Amount) string {
	// Arrays indexed by Family: totals in g or ml for mass and volume, in the unit itself
	// for the other families; shown is the unit to display, seen marks a family present.
	var totals [familyCount]float64
	var shown [familyCount]Unit
	var seen [familyCount]bool
	for _, a := range amounts {
		if !a.counts() {
			continue
		}
		f := a.Unit.Family()
		totals[f] += a.scaled() * float64(units[a.Unit].factor)
		if !seen[f] {
			shown[f] = a.Unit
			seen[f] = true
		} else if shown[f] != a.Unit {
			// Only mass and volume have several units, so only they can get here.
			shown[f] = f.baseUnit()
		}
	}

	var parts []string
	for f := range familyCount {
		if seen[f] {
			parts = append(parts, formatRounded(f, totals[f], shown[f]))
		}
	}
	return strings.Join(parts, " + ")
}

// formatRounded rounds the positive total of a family and formats it. For mass and volume
// the total is in g or ml and unit is the unit to show below 1 000.
func formatRounded(f Family, total float64, unit Unit) string {
	switch f {
	case FamilyMass, FamilyVolume:
		n := roundMetric(total)
		if n >= bigThreshold {
			// To 0.1 kg or l, half-way up, in integers: 1250 g → (1250 + 50) / 100 = 13.
			tenths := (n + 50) / 100
			return withUnit(formatDecimal(tenths, 10), f.bigUnit(), false)
		}
		// n is a whole number of g or ml: shown in cl it has at most one decimal
		// (495 ml → 49,5 cl), in kg or l at most three (250 g → 0,25 kg).
		return withUnit(formatDecimal(n, units[unit].factor), unit, false)
	case FamilyPiece:
		n := roundUp(total)
		return withUnit(formatDecimal(n, 1), unit, n >= 2)
	default: // tablespoon, teaspoon, pinch
		halves := roundUp(total * 2)
		return withUnit(formatDecimal(halves*5, 10), unit, halves >= 4)
	}
}

// roundMetric rounds a positive quantity of g or ml: to 1 below 100, to 5 from 100,
// half-way up, and never to 0.
func roundMetric(x float64) int64 {
	var n int64
	if x < 100 {
		n = int64(math.Floor(x + 0.5 + epsilon))
	} else {
		n = 5 * int64(math.Floor(x/5+0.5+epsilon))
	}
	return max(n, 1)
}

// roundUp rounds a positive number up to a whole number, at least 1.
func roundUp(x float64) int64 {
	return max(int64(math.Ceil(x-epsilon)), 1)
}

// formatExact formats a stored quantity without rounding, in its unit, or in kg or l
// from 1 000 g or ml. Stored quantities have at most three decimals (T5), so the work is
// done in integer thousandths of the unit.
func formatExact(q float64, u Unit) string {
	thousandths := int64(math.Round(q * 1000))
	f := u.Family()
	if f.metric() {
		base := thousandths * units[u].factor // thousandths of g or ml
		if base >= bigThreshold*1000 {
			return withUnit(formatDecimal(base, 1000*1000), f.bigUnit(), false)
		}
	}
	return withUnit(formatDecimal(thousandths, 1000), u, thousandths >= 2000)
}

// withUnit joins a formatted number and the label of its unit with a space.
func withUnit(number string, u Unit, plural bool) string {
	return number + " " + u.label(plural)
}

// formatDecimal formats the positive number n ÷ div, where div is 1, 10, 100…, with a
// decimal comma and no trailing zero: formatDecimal(125, 100) = "1,25",
// formatDecimal(10, 10) = "1".
func formatDecimal(n, div int64) string {
	whole := strconv.FormatInt(n/div, 10)
	frac := n % div
	if frac == 0 {
		return whole
	}
	width := len(strconv.FormatInt(div, 10)) - 1 // number of decimals: 2 for 100
	digits := fmt.Sprintf("%0*d", width, frac)   // 5 with width 3 → "005"
	return whole + "," + strings.TrimRight(digits, "0")
}
