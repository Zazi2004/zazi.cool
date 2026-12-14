import { describe, expect, it } from "vitest";
import type { RecipeSummary } from "../types";
import { allTags, filterRecipes, noResultText } from "./filter";

function recipe(id: number, title: string, tags: string[] = []): RecipeSummary {
  return { id, title, servings: 4, tags, photoId: null };
}

const recipes = [
  recipe(1, "Crème brûlée", ["dessert"]),
  recipe(2, "Curry de lentilles", ["rapide", "végé"]),
  recipe(3, "Gratin dauphinois", ["four", "végé"]),
  recipe(4, "Quiche lorraine", ["four"]),
  recipe(5, "Salade de pois chiches", ["végé"]),
];

describe("CA7", () => {
  it("three « végé » recipes, one also « rapide »: both chips keep only that one", () => {
    expect(filterRecipes(recipes, "", ["végé"]).map((r) => r.id)).toEqual([2, 3, 5]);
    expect(filterRecipes(recipes, "", ["végé", "rapide"]).map((r) => r.id)).toEqual([2]);
  });

  it("« creme » finds « Crème brûlée »", () => {
    expect(filterRecipes(recipes, "creme", []).map((r) => r.title)).toEqual(["Crème brûlée"]);
  });
});

describe("filterRecipes", () => {
  it("keeps everything without query nor tag, in the same order", () => {
    expect(filterRecipes(recipes, "  ", [])).toEqual(recipes);
  });

  it("ignores case, accents and extra spaces of the query", () => {
    expect(filterRecipes(recipes, "  GRATIN   Dauph", []).map((r) => r.id)).toEqual([3]);
    expect(filterRecipes(recipes, "brulee", []).map((r) => r.id)).toEqual([1]);
  });

  it("combines the query and the tags", () => {
    expect(filterRecipes(recipes, "quiche", ["végé"])).toEqual([]);
    expect(filterRecipes(recipes, "quiche", ["four"]).map((r) => r.id)).toEqual([4]);
  });

  it("compares tags by key", () => {
    expect(filterRecipes(recipes, "", ["VEGE"]).map((r) => r.id)).toEqual([2, 3, 5]);
  });
});

describe("allTags", () => {
  it("is the union of the tags, once each, sorted by key", () => {
    expect(allTags(recipes)).toEqual(["dessert", "four", "rapide", "végé"]);
  });

  it("sorts « été » with the e", () => {
    expect(allTags([recipe(1, "a", ["four", "été", "dimanche"])])).toEqual([
      "dimanche",
      "été",
      "four",
    ]);
  });

  it("is empty without recipes", () => {
    expect(allTags([])).toEqual([]);
  });
});

describe("noResultText", () => {
  it("gives the text of the mock-up", () => {
    expect(noResultText(" tartiflette ", ["four"])).toEqual({
      title: "Aucune recette pour «\u00a0tartiflette\u00a0»",
      detail: "Avec l’étiquette four. Vérifie l’orthographe ou retire des étiquettes.",
    });
  });

  it("lists several tags", () => {
    expect(noResultText("x", ["four", "rapide", "été"]).detail).toBe(
      "Avec les étiquettes four, rapide et été. Vérifie l’orthographe ou retire des étiquettes.",
    );
  });

  it("without tags, speaks only of the spelling", () => {
    expect(noResultText("tartiflette", []).detail).toBe("Vérifie l’orthographe.");
  });

  it("without query, speaks only of the tags", () => {
    expect(noResultText("", ["four", "dessert"])).toEqual({
      title: "Aucune recette avec toutes ces étiquettes",
      detail: "Avec les étiquettes four et dessert. Retire des étiquettes.",
    });
  });
});
