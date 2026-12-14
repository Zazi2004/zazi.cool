// Client of the JSON API (spec §7). Errors carry the code and the French message
// sent by the server, so screens can show `message` as is.

import type { ApiErrorBody, Ingredient, Recipe, RecipeSummary, Session } from "./types";

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
  }
}

const networkMessage = "Impossible de joindre le serveur. Réessaie.";
const genericMessage = "Une erreur est survenue. Réessaie.";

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
  let code = "error";
  let message = genericMessage;
  try {
    const payload = (await res.json()) as Partial<ApiErrorBody>;
    code = payload.error ?? code;
    message = payload.message ?? message;
  } catch {
    // The body is not JSON (a proxy error page, for instance): keep the defaults.
  }
  throw new ApiError(res.status, code, message);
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
