import { describe, expect, it } from "vitest";
import { suggest } from "./suggest";

const ingredients = ["oignon", "oignon rouge", "Échalote", "lentilles corail", "crème fraîche"];

describe("suggest", () => {
  it("offers nothing for an empty query", () => {
    expect(suggest(ingredients, "  ")).toEqual({ matches: [], create: null });
  });

  it("matches without case nor accents, and offers to create the query", () => {
    expect(suggest(ingredients, "OIGN")).toEqual({
      matches: ["oignon", "oignon rouge"],
      create: "OIGN",
    });
    expect(suggest(ingredients, "echal").matches).toEqual(["Échalote"]);
    expect(suggest(ingredients, "creme").matches).toEqual(["crème fraîche"]);
  });

  // CA6: typing « Oignon » proposes « oignon » and no « Créer ».
  it("CA6: no « Créer » when a name has the exact key", () => {
    expect(suggest(ingredients, " Oignon ")).toEqual({
      matches: ["oignon", "oignon rouge"],
      create: null,
    });
  });

  it("normalises the spaces of the name to create", () => {
    expect(suggest(ingredients, "  lait   de coco ").create).toBe("lait de coco");
  });

  it("leaves out the excluded names, which still count as existing", () => {
    expect(suggest(["végé", "rapide", "four"], "VEGE", { exclude: ["végé"] })).toEqual({
      matches: [],
      create: null,
    });
    expect(suggest(["végé", "rapide", "four"], "r", { exclude: ["rapide"] }).matches).toEqual([
      "four",
    ]);
  });

  it("keeps at most `limit` matches", () => {
    const names = Array.from({ length: 20 }, (_, i) => `sel ${i}`);
    expect(suggest(names, "sel", { limit: 5 }).matches).toHaveLength(5);
  });
});
