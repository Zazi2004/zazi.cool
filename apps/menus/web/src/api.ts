// Client of the JSON API (spec §7). Errors carry the code and the French message
// sent by the server, so screens can show `message` as is.

import type {
  ApiErrorBody,
  Ingredient,
  IngredientExistsBody,
  Recipe,
  RecipeInput,
  RecipeSummary,
  Session,
  ShoppingList,
} from "./types";

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  /** The JSON body of the error, for the answers that carry more than a message. */
  readonly body: unknown;

  constructor(status: number, code: string, message: string, body: unknown = null) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.body = body;
  }
}

export const networkMessage = "Impossible de joindre le serveur. Réessaie.";
const genericMessage = "Une erreur est survenue. Réessaie.";

/**
 * The error of a failed answer, from its status and body text: the code and French
 * message of the server's JSON, or the defaults when the body is not JSON (a proxy error
 * page, for instance). Shared with the photo upload (`lib/upload.ts`).
 */
export function errorFrom(status: number, text: string): ApiError {
  let payload: Partial<ApiErrorBody> | null = null;
  try {
    payload = JSON.parse(text) as Partial<ApiErrorBody> | null;
  } catch {
    // Not JSON: keep the defaults.
  }
  return new ApiError(
    status,
    payload?.error ?? "error",
    payload?.message ?? genericMessage,
    payload,
  );
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  let res: Response;
  try {
    res = await fetch(path, {
      method,
      credentials: "same-origin",
      headers: body === undefined ? undefined : { "Content-Type": "application/json" },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  } catch {
    throw new ApiError(0, "network", networkMessage);
  }
  if (res.ok) {
    return (res.status === 204 ? undefined : await res.json()) as T;
  }
  let text = "";
  try {
    text = await res.text();
  } catch {
    // The body was cut: errorFrom keeps the defaults.
  }
  throw errorFrom(res.status, text);
}

/** Resolves to false when there is no valid session; other failures are thrown. */
export async function hasSession(): Promise<boolean> {
  try {
    const session = await request<Session>("GET", "/api/session");
    return session.authenticated;
  } catch (e) {
    if (e instanceof ApiError && e.status === 401) return false;
    throw e;
  }
}

export function login(password: string): Promise<void> {
  return request("POST", "/api/login", { password });
}

export function logout(): Promise<void> {
  return request("POST", "/api/logout");
}

export function listIngredients(): Promise<Ingredient[]> {
  return request("GET", "/api/ingredients");
}

/**
 * Creates an ingredient, or gives back the one that already has this name (409
 * `ingredient_exists`, CA6): either way the caller gets an ingredient to select.
 */
export async function createIngredient(name: string): Promise<Ingredient> {
  try {
    return await request<Ingredient>("POST", "/api/ingredients", { name, pantry: false });
  } catch (e) {
    if (e instanceof ApiError && e.code === "ingredient_exists") {
      const existing = (e.body as Partial<IngredientExistsBody> | null)?.ingredient;
      if (existing) return existing;
    }
    throw e;
  }
}

/** Changes only the fields given; 409 `ingredient_exists` when another ingredient has the name. */
export function updateIngredient(
  id: number,
  patch: { name?: string; pantry?: boolean },
): Promise<Ingredient> {
  return request("PATCH", `/api/ingredients/${id}`, patch);
}

/** 409 `ingredient_in_use` when a recipe uses it. */
export function deleteIngredient(id: number): Promise<void> {
  return request("DELETE", `/api/ingredients/${id}`);
}

/** Every recipe, sorted by title key; the grid filters it on the front (spec §5). */
export function listRecipes(): Promise<RecipeSummary[]> {
  return request("GET", "/api/recipes");
}

/**
 * One recipe; with `servings`, its quantities are scaled and rounded by the server
 * (`display`), the stored recipe is unchanged. 404 `not_found` when it does not exist.
 */
export function getRecipe(id: number, servings?: number): Promise<Recipe> {
  const query = servings === undefined ? "" : `?servings=${servings}`;
  return request("GET", `/api/recipes/${id}${query}`);
}

export function deleteRecipe(id: number): Promise<void> {
  return request("DELETE", `/api/recipes/${id}`);
}

/** 422 `invalid_recipe` (message for the user), 409 `title_taken`. */
export function createRecipe(input: RecipeInput): Promise<Recipe> {
  return request("POST", "/api/recipes", input);
}

/** Full replacement; same errors as createRecipe, and 404 `not_found`. */
export function updateRecipe(id: number, input: RecipeInput): Promise<Recipe> {
  return request("PUT", `/api/recipes/${id}`, input);
}

/** The selection and its shopping list (spec §4); every write answers the whole list. */
export function getShopping(): Promise<ShoppingList> {
  return request("GET", "/api/shopping");
}

/**
 * Adds a recipe to the selection or changes its servings; without `servings`, the
 * recipe's own. 404 `not_found` when the recipe does not exist.
 */
export function selectRecipe(recipeId: number, servings?: number): Promise<ShoppingList> {
  return request(
    "PUT",
    `/api/shopping/recipes/${recipeId}`,
    servings === undefined ? {} : { servings },
  );
}

/** 404 `not_found` when the recipe is not in the selection. */
export function unselectRecipe(recipeId: number): Promise<ShoppingList> {
  return request("DELETE", `/api/shopping/recipes/${recipeId}`);
}

/** 404 `not_found` when no selected recipe uses the ingredient. */
export function setItemChecked(ingredientId: number, checked: boolean): Promise<ShoppingList> {
  return request("PUT", `/api/shopping/items/${ingredientId}`, { checked });
}

/** 422 `invalid_extra` (empty, too long, too many), with a message for the user. */
export function addExtra(label: string): Promise<ShoppingList> {
  return request("POST", "/api/shopping/extras", { label });
}

export function deleteExtra(id: number): Promise<ShoppingList> {
  return request("DELETE", `/api/shopping/extras/${id}`);
}

/** « Nouvelle liste »: empties recipes, choices and extras. */
export function clearShopping(): Promise<ShoppingList> {
  return request("DELETE", "/api/shopping");
}
