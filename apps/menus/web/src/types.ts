// Types of the JSON API (spec §7), word for word. The Go handlers produce this shape;
// the golden files in src/golden/ (written by the Go tests) are checked against these
// types in golden.test.ts, so a field renamed on one side only fails the build.

/** Body of every error response: a stable code and a French message to show as is. */
export interface ApiErrorBody {
  error: string;
  message: string;
}

/** GET /api/session, reached only with a valid session (401 otherwise). */
export interface Session {
  authenticated: boolean;
}

/** An entry of the ingredient catalogue; usedBy counts the recipes that use it. */
export interface Ingredient {
  id: number;
  name: string;
  pantry: boolean;
  usedBy: number;
}

/** 409 of POST /api/ingredients: the name is taken, `ingredient` is the existing one (CA6). */
export interface IngredientExistsBody extends ApiErrorBody {
  ingredient: Ingredient;
}

export type Unit = "g" | "kg" | "ml" | "cl" | "l" | "piece" | "tbsp" | "tsp" | "pinch";

/** Nutrition values of one serving; null = not given. */
export interface Macros {
  kcal: number | null;
  protein: number | null;
  carbs: number | null;
  fat: number | null;
}

/** A recipe of GET /api/recipes, sorted by title (case and accents ignored). */
export interface RecipeSummary {
  id: number;
  title: string;
  servings: number;
  tags: string[];
  photoId: number | null;
}

export interface RecipeLine {
  ingredientId: number;
  name: string;
  pantry: boolean;
  quantity: number | null;
  unit: Unit | null;
  note: string;
  /** Quantity rounded and formatted by Go ("150 g", "" when none). */
  display: string;
}

/** GET /api/recipes/{id}?servings=N, and the answer of POST and PUT. */
export interface Recipe extends RecipeSummary {
  /** = servings unless ?servings=N. */
  shownServings: number;
  ingredients: RecipeLine[];
  steps: string[];
  /** Per serving. */
  macros: Macros;
}

/** Body of POST /api/recipes and PUT /api/recipes/{id} (full replacement). */
export interface RecipeInput {
  title: string;
  servings: number;
  tags: string[];
  photoId: number | null;
  ingredients: { ingredientId: number; quantity: number | null; unit: Unit | null; note: string }[];
  steps: string[];
  macros: Macros;
}

export interface ShoppingItem {
  ingredientId: number;
  name: string;
  pantry: boolean;
  /** "100 g + 2 pièces", "" when no quantity. */
  display: string;
  checked: boolean;
}

/** GET /api/shopping, and the answer of every write under /api/shopping. */
export interface ShoppingList {
  recipes: { recipeId: number; title: string; servings: number }[];
  /** pantry = false, alphabetical order. */
  toBuy: ShoppingItem[];
  /** pantry = true, alphabetical order. */
  pantry: ShoppingItem[];
  extras: { id: number; label: string }[];
  /** Exported text of spec §4, built by Go. */
  exportText: string;
  /** shortcuts:// URL carrying exportText, built by Go. */
  shortcutUrl: string;
}

/**
 * Answer of POST /api/photos (`201 {id}` in the §7 table): the id to put in
 * RecipeInput.photoId. The photo is served by GET /api/photos/{id}?size=card|full.
 */
export interface PhotoUpload {
  id: number;
}
