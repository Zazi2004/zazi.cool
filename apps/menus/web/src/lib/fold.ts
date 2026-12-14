// The comparison key of names on the front, aligned on recipe.Key in Go: lower case,
// French accents removed by a table, spaces trimmed and runs of spaces reduced to one.
// It only filters what is shown (search); uniqueness is decided by the server (NF2).
// golden/fold.json, written by the Go tests, keeps both sides identical.

const FOLD: Record<string, string> = {
  à: "a",
  â: "a",
  ä: "a",
  ç: "c",
  é: "e",
  è: "e",
  ê: "e",
  ë: "e",
  î: "i",
  ï: "i",
  ô: "o",
  ö: "o",
  ù: "u",
  û: "u",
  ü: "u",
  ÿ: "y",
  œ: "oe",
  æ: "ae",
};

export function fold(text: string): string {
  let out = "";
  for (const ch of text.toLowerCase()) out += FOLD[ch] ?? ch;
  return out.trim().split(/\s+/).filter(Boolean).join(" ");
}
