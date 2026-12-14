import { fold } from "./fold";

export interface Suggestions {
  /** The names whose key contains the key of the query, in the order given. */
  matches: string[];
  /** The query to offer as « Créer « … » », or null when a name has its exact key. */
  create: string | null;
}

/**
 * The options of an autocompletion (ingredients, tags): names matching the query
 * without case nor accents (`fold`, aligned on Go's `recipe.Key`), then « Créer » when
 * none is exactly the query. Names in `exclude` (by key) are left out of the matches
 * but still count as existing.
 */
export function suggest(
  names: readonly string[],
  query: string,
  { limit = 8, exclude = [] }: { limit?: number; exclude?: readonly string[] } = {},
): Suggestions {
  const q = fold(query);
  if (q === "") return { matches: [], create: null };
  const excluded = new Set(exclude.map(fold));
  const exact = names.some((n) => fold(n) === q) || excluded.has(q);
  const matches = names
    .filter((n) => !excluded.has(fold(n)) && fold(n).includes(q))
    .slice(0, limit);
  return { matches, create: exact ? null : query.trim().replace(/\s+/g, " ") };
}
