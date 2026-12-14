import type { Unit } from "../types";

// The only number conversion made on the front (spec §4, NF2): what the user typed in
// the quantity field becomes a number. The bounds (≤ 100 000, 3 decimals at most) are
// checked by Go, whose 422 message is shown as is.

export type ParsedQuantity = { ok: true; value: number | null } | { ok: false; error: string };

export const quantityFormatError = "Saisis une quantité comme 1/2, 1 1/2 ou 1,5.";
export const quantityPositiveError = "La quantité doit être supérieure à 0.";

const decimal = /^\d+(?:[.,]\d+)?$|^[.,]\d+$/;
const fraction = /^(\d+)\/(\d+)$/;
const mixed = /^(\d+)\s+(\d+)\/(\d+)$/;

/**
 * « 1,5 », « 1.5 », « 1/2 », « 1 1/2 », spaces around allowed; empty → null (a line
 * without quantity). Zero, a negative number, a zero denominator or text is an error.
 */
export function parseQuantity(text: string): ParsedQuantity {
  const input = text.trim().replace(/\s+/g, " ");
  if (input === "") return { ok: true, value: null };
  if (input.startsWith("-")) return { ok: false, error: quantityPositiveError };

  let value: number;
  let match: RegExpExecArray | null;
  if (decimal.test(input)) {
    value = Number(input.replace(",", "."));
  } else if ((match = fraction.exec(input))) {
    value = divide(match[1], match[2]);
  } else if ((match = mixed.exec(input))) {
    value = Number(match[1]) + divide(match[2], match[3]);
  } else {
    return { ok: false, error: quantityFormatError };
  }
  if (!Number.isFinite(value)) return { ok: false, error: quantityFormatError };
  if (value <= 0) return { ok: false, error: quantityPositiveError };
  return { ok: true, value };
}

function divide(numerator: string | undefined, denominator: string | undefined): number {
  const d = Number(denominator);
  return d === 0 ? Number.NaN : Number(numerator) / d;
}

/** The units of spec §4, in the order of the 3 × 3 grid of the design. */
export const units: readonly { code: Unit; label: string; plural: string }[] = [
  { code: "g", label: "g", plural: "g" },
  { code: "kg", label: "kg", plural: "kg" },
  { code: "ml", label: "ml", plural: "ml" },
  { code: "cl", label: "cl", plural: "cl" },
  { code: "l", label: "l", plural: "l" },
  { code: "piece", label: "pièce", plural: "pièces" },
  { code: "tbsp", label: "c. à soupe", plural: "c. à soupe" },
  { code: "tsp", label: "c. à café", plural: "c. à café" },
  { code: "pinch", label: "pincée", plural: "pincées" },
];

const number = new Intl.NumberFormat("fr-FR", { maximumFractionDigits: 3 });

/** A stored quantity back in the field, with a decimal comma (0.5 → « 0,5 »). */
export function quantityText(value: number | null): string {
  return value === null ? "" : number.format(value).replace(/\s/g, "");
}

/**
 * The quantity of a form row, as typed: « 200 g », « 2 pièces », « 0,5 pièce ».
 * Unlike the recipe page (`display`, computed by Go), nothing is rounded nor
 * converted: the form shows what will be saved.
 */
export function quantityLabel(value: number | null, unit: Unit | null): string {
  if (value === null || unit === null) return "";
  const u = units.find((x) => x.code === unit);
  const name = u ? (value >= 2 ? u.plural : u.label) : unit;
  return `${number.format(value)} ${name}`;
}
