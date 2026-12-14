import { describe, expect, it } from "vitest";
import type { Ingredient } from "../types";
import { search, sections, usageLabel } from "./ingredients";

const item = (id: number, name: string): Ingredient => ({ id, name, pantry: false, usedBy: 0 });
// Sorted by key, as the API returns them.
const list = [
  item(1, "Cumin"),
  item(2, "curry"),
  item(3, "Échalote"),
  item(4, "Œufs"),
  item(5, "Oignon"),
];

describe("sections", () => {
  it("letters follow the key: no accent, capitals, ligature under its first letter", () => {
    expect(sections(list).map((s) => [s.letter, s.items.map((i) => i.name)])).toEqual([
      ["C", ["Cumin", "curry"]],
      ["E", ["Échalote"]],
      ["O", ["Œufs", "Oignon"]],
    ]);
  });

  it("an empty list has no section", () => {
    expect(sections([])).toEqual([]);
  });
});

describe("search", () => {
  it("ignores case, accents and extra spaces", () => {
    expect(search(list, "  ECHAL ").map((i) => i.name)).toEqual(["Échalote"]);
    expect(search(list, "oeu").map((i) => i.name)).toEqual(["Œufs"]);
    expect(search(list, "cu").map((i) => i.name)).toEqual(["Cumin", "curry"]);
  });

  it("an empty query keeps everything", () => {
    expect(search(list, "  ")).toBe(list);
  });
});

describe("usageLabel", () => {
  it.each([
    [0, "utilisé dans aucune recette"],
    [1, "utilisé dans 1 recette"],
    [3, "utilisé dans 3 recettes"],
  ])("%i", (n, want) => {
    expect(usageLabel(n)).toBe(want);
  });
});
