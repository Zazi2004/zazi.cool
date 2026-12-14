import type { Macros } from "../types";

const number = new Intl.NumberFormat("fr-FR", { maximumFractionDigits: 1 });

/** The four cells of the block, in the order of the design. */
export const macroCells: readonly { key: keyof Macros; label: string; unit: string }[] = [
  { key: "kcal", label: "kcal", unit: "" },
  { key: "protein", label: "protéines", unit: "g" },
  { key: "carbs", label: "glucides", unit: "g" },
  { key: "fat", label: "lipides", unit: "g" },
];

/** Whether at least one of the four values is given: the block is hidden otherwise. */
export function hasMacros(macros: Macros): boolean {
  return macroCells.some((c) => macros[c.key] !== null);
}

/**
 * A stored value as shown (decimal comma, at most one decimal, as validated by Go), a
 * no-break space before the unit; « — » when not given.
 */
export function formatMacro(value: number | null, unit: string): string {
  if (value === null) return "—";
  const text = number.format(value);
  return unit ? `${text} ${unit}` : text;
}
