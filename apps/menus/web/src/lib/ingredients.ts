import type { Ingredient } from "../types";
import { fold } from "./fold";

/** A letter of the list and its ingredients, in the order of the server. */
export interface IngredientSection {
  letter: string;
  items: Ingredient[];
}

/**
 * Groups a list already sorted by key (as the API returns it) under section letters:
 * the first letter of the key, in capitals and without accent (« Échalote » under E,
 * « Œufs » under O, spec §5).
 */
export function sections(list: Ingredient[]): IngredientSection[] {
  const out: IngredientSection[] = [];
  for (const item of list) {
    const letter = (fold(item.name)[0] ?? "").toUpperCase();
    const last = out.at(-1);
    if (last && last.letter === letter) last.items.push(item);
    else out.push({ letter, items: [item] });
  }
  return out;
}

/** Keeps the ingredients whose key contains the key of the query. */
export function search(list: Ingredient[], query: string): Ingredient[] {
  const q = fold(query);
  return q === "" ? list : list.filter((item) => fold(item.name).includes(q));
}

/** « utilisé dans aucune recette », « … 1 recette », « … 3 recettes ». */
export function usageLabel(usedBy: number): string {
  if (usedBy === 0) return "utilisé dans aucune recette";
  return `utilisé dans ${usedBy} recette${usedBy > 1 ? "s" : ""}`;
}
