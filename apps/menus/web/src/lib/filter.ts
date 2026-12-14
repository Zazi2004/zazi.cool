// Filtering of the recipe grid (spec §5): the one business rule the front applies itself,
// on the full list of GET /api/recipes. Titles and tags are compared by their fold key,
// so « creme » finds « Crème brûlée ».

import type { RecipeSummary } from "../types";
import { fold } from "./fold";

/** Every tag used by a recipe, once, sorted by key (as the server sorts them). */
export function allTags(recipes: RecipeSummary[]): string[] {
  const byKey = new Map<string, string>();
  for (const recipe of recipes) {
    for (const tag of recipe.tags) {
      const key = fold(tag);
      if (!byKey.has(key)) byKey.set(key, tag);
    }
  }
  return [...byKey.entries()].sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0)).map(([, t]) => t);
}

/**
 * Keeps the recipes whose title contains the query and that have **all** the selected
 * tags (AND). The order of the list is kept.
 */
export function filterRecipes(
  recipes: RecipeSummary[],
  query: string,
  tags: readonly string[],
): RecipeSummary[] {
  const q = fold(query);
  const wanted = tags.map(fold);
  return recipes.filter((recipe) => {
    if (q !== "" && !fold(recipe.title).includes(q)) return false;
    const has = new Set(recipe.tags.map(fold));
    return wanted.every((tag) => has.has(tag));
  });
}

/** « four », « four et rapide », « four, rapide et été ». */
function joinTags(tags: readonly string[]): string {
  if (tags.length <= 1) return tags.join("");
  return `${tags.slice(0, -1).join(", ")} et ${tags.at(-1)}`;
}

/** The texts of the « no result » state (DESIGN §4, recettes-aucun). */
export function noResultText(
  query: string,
  tags: readonly string[],
): { title: string; detail: string } {
  const q = query.trim();
  const withTags =
    tags.length === 0
      ? ""
      : `Avec ${tags.length > 1 ? "les étiquettes" : "l’étiquette"} ${joinTags(tags)}. `;
  if (q === "") {
    return {
      title: "Aucune recette avec toutes ces étiquettes",
      detail: `${withTags}Retire des étiquettes.`,
    };
  }
  return {
    // Non-breaking spaces keep the quotes with the query (French typography).
    title: `Aucune recette pour «\u00a0${q}\u00a0»`,
    detail:
      tags.length === 0
        ? "Vérifie l’orthographe."
        : `${withTags}Vérifie l’orthographe ou retire des étiquettes.`,
  };
}
