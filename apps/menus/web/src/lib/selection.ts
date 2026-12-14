// The selection shared by every screen (spec §4 « Sélection »): the last ShoppingList
// sent by the server, loaded at startup and replaced by the answer of each write. The
// server computes everything (NF2); the front only patches what a tap changes until
// the answer arrives, and goes back to the list it had when that answer is an error.

import { useSyncExternalStore } from "react";
import { ApiError, getShopping } from "../api";
import type { ShoppingList } from "../types";

type SelectedRecipe = ShoppingList["recipes"][number];

/** « 1 portion », « 4 portions ». */
export function servingsLabel(n: number): string {
  return `${n} portion${n >= 2 ? "s" : ""}`;
}

/** « 1 recette », « 3 recettes » (SelectionBar). */
export function recipesLabel(n: number): string {
  return `${n} recette${n >= 2 ? "s" : ""}`;
}

/** Accessible text of the badge of the « Courses » tab. */
export function badgeLabel(n: number): string {
  return n >= 2 ? `${n} recettes sélectionnées` : `${n} recette sélectionnée`;
}

/** The servings of a recipe in the selection, or undefined when it is not in it. */
export function selectedServings(list: ShoppingList | null, recipeId: number): number | undefined {
  return list?.recipes.find((r) => r.recipeId === recipeId)?.servings;
}

export interface SelectionButton {
  /** What a tap does: add the recipe, remove it, or save the servings shown. */
  action: "add" | "remove" | "update";
  label: string;
  variant: "primary" | "secondary";
  /** aria-pressed: true only when the recipe is in the list with the servings shown. */
  pressed: boolean;
  /** A ✓ after the label (« Dans la liste · N portions ✓ »). */
  check: boolean;
}

/**
 * The selection button of a recipe page (DESIGN §4 « Fiche recette »), from the
 * servings of the recipe in the selection (undefined when absent) and those shown.
 */
export function selectionButton(selected: number | undefined, shown: number): SelectionButton {
  const servings = servingsLabel(shown);
  if (selected === undefined) {
    return {
      action: "add",
      label: `Ajouter à la liste · ${servings}`,
      variant: "primary",
      pressed: false,
      check: false,
    };
  }
  if (selected === shown) {
    return {
      action: "remove",
      label: `Dans la liste · ${servings}`,
      variant: "secondary",
      pressed: true,
      check: true,
    };
  }
  return {
    action: "update",
    label: `Mettre à jour · ${servings}`,
    variant: "primary",
    pressed: false,
    check: false,
  };
}

/** Whether the send buttons can be used: the server's text is empty when nothing is checked. */
export function canSend(list: ShoppingList): boolean {
  return list.exportText !== "";
}

// Optimistic patches: what a tap shows until the server's list replaces it.

/** Adds the recipe at the end, or changes its servings where it is. */
export function withRecipe(list: ShoppingList, recipe: SelectedRecipe): ShoppingList {
  const found = list.recipes.some((r) => r.recipeId === recipe.recipeId);
  return {
    ...list,
    recipes: found
      ? list.recipes.map((r) => (r.recipeId === recipe.recipeId ? recipe : r))
      : [...list.recipes, recipe],
  };
}

export function withoutRecipe(list: ShoppingList, recipeId: number): ShoppingList {
  return { ...list, recipes: list.recipes.filter((r) => r.recipeId !== recipeId) };
}

export function withChecked(
  list: ShoppingList,
  ingredientId: number,
  checked: boolean,
): ShoppingList {
  const patch = (items: ShoppingList["toBuy"]) =>
    items.map((it) => (it.ingredientId === ingredientId ? { ...it, checked } : it));
  return { ...list, toBuy: patch(list.toBuy), pantry: patch(list.pantry) };
}

export function withoutExtra(list: ShoppingList, id: number): ShoppingList {
  return { ...list, extras: list.extras.filter((e) => e.id !== id) };
}

export interface SelectionState {
  /** null until the first answer. */
  list: ShoppingList | null;
  /** The first load failed: there is nothing to show. */
  failed: boolean;
  /** Message of the last failed write, for the screen to show. */
  error: string | null;
  /**
   * A write is in flight: the list shows the tap, but its exportText and shortcutUrl still
   * come from the previous answer. Sending and copying wait for the server's list.
   */
  pending: boolean;
}

export type WriteResult = { ok: true } | { ok: false; error: unknown };

export interface WriteOptions {
  /** What to show until the answer arrives. */
  optimistic?: (list: ShoppingList) => ShoppingList;
  /** false: the caller shows the error itself (next to a field, in a sheet). */
  report?: boolean;
}

export interface SelectionStore {
  get(): SelectionState;
  subscribe(listener: () => void): () => void;
  /** Loads the list again (CA12: another device may have changed it). */
  refresh(): Promise<void>;
  /** Sends one write; only the answer of the last request started is applied. */
  write(request: () => Promise<ShoppingList>, options?: WriteOptions): Promise<WriteResult>;
}

const writeErrorMessage = "La liste de courses n'a pas été enregistrée. Réessaie.";

export function createSelection(load: () => Promise<ShoppingList>): SelectionStore {
  let state: SelectionState = { list: null, failed: false, error: null, pending: false };
  const listeners = new Set<() => void>();
  // Every request takes a ticket; only the answer of the last one changes the list.
  let last = 0;
  let writing = 0;

  function set(patch: Partial<SelectionState>) {
    state = { ...state, ...patch };
    listeners.forEach((listener) => listener());
  }

  async function refresh() {
    // A write in flight brings back a list at least as fresh as this one would be.
    if (writing > 0) return;
    const ticket = ++last;
    try {
      const list = await load();
      if (ticket === last) set({ list, failed: false });
    } catch {
      // A list on screen stays there; without one, the screen offers to retry.
      if (ticket === last && state.list === null) set({ failed: true });
    }
  }

  async function write(
    request: () => Promise<ShoppingList>,
    { optimistic, report = true }: WriteOptions = {},
  ): Promise<WriteResult> {
    const before = state.list;
    const ticket = ++last;
    writing++;
    set({ error: null, pending: true, list: optimistic && before ? optimistic(before) : before });
    let result: WriteResult;
    try {
      const list = await request();
      if (ticket === last) set({ list, failed: false });
      result = { ok: true };
    } catch (error) {
      result = { ok: false, error };
      if (ticket === last) {
        // 404: the list was out of date (changed on another device), not a failure to show.
        const outdated = error instanceof ApiError && error.status === 404;
        const message = error instanceof ApiError ? error.message : writeErrorMessage;
        set({ list: before, error: report && !outdated ? message : null });
      }
    } finally {
      writing--;
      if (writing === 0) set({ pending: false });
    }
    // After a failure, the server's list tells what was really saved.
    if (!result.ok && ticket === last) void refresh();
    return result;
  }

  return {
    get: () => state,
    subscribe(listener) {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
    refresh,
    write,
  };
}

/** The selection of the app, shared by the TabBar, the grid, the recipe page and Courses. */
export const selection = createSelection(getShopping);

export function useSelection(): SelectionState {
  return useSyncExternalStore(selection.subscribe, selection.get);
}
