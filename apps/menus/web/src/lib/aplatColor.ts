// The flat color of a recipe without photo (DESIGN §2 « aplatColor »): a simple hash of
// the title picks one of eight colors, each dark enough for a white initial. The same
// title always gets the same color, in both themes.

export const APLAT = [
  "#2F6FB0",
  "#C24A12",
  "#6B3FA0",
  "#1F7A5A",
  "#B0306A",
  "#3A4FA0",
  "#8A4B12",
  "#A0322A",
] as const;

/** The initial on every flat color: white, in both themes. */
export const APLAT_TEXT = "#FFFFFF";

export function aplatColor(title: string): string {
  const sum = [...title].reduce((s, ch) => s + ch.charCodeAt(0), 0);
  return APLAT[sum % APLAT.length] ?? APLAT[0];
}

/** The letter shown on the flat color: the first character of the title, in capitals. */
export function initialOf(title: string): string {
  const first = [...title.trim()][0] ?? "";
  return first.toLocaleUpperCase("fr");
}
