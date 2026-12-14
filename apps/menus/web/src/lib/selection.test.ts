import { describe, expect, it, vi } from "vitest";
import { ApiError } from "../api";
import type { ShoppingList } from "../types";
import {
  badgeLabel,
  canSend,
  createSelection,
  recipesLabel,
  selectedServings,
  selectionButton,
  withChecked,
  withoutExtra,
  withoutRecipe,
  withRecipe,
} from "./selection";

function list(recipes: [number, number][] = [], exportText = ""): ShoppingList {
  return {
    recipes: recipes.map(([recipeId, servings]) => ({
      recipeId,
      title: `Recette ${recipeId}`,
      servings,
    })),
    toBuy: [{ ingredientId: 1, name: "Riz", pantry: false, display: "300 g", checked: true }],
    pantry: [{ ingredientId: 2, name: "Sel", pantry: true, display: "", checked: false }],
    extras: [{ id: 7, label: "Papier toilette" }],
    exportText,
    shortcutUrl: "",
  };
}

/** A promise settled from the test, to choose the order the answers arrive in. */
function deferred<T>() {
  let resolve!: (value: T) => void;
  let reject!: (reason: unknown) => void;
  const promise = new Promise<T>((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}

describe("selectionButton", () => {
  it("adds a recipe that is not in the list", () => {
    expect(selectionButton(undefined, 4)).toEqual({
      action: "add",
      label: "Ajouter à la liste · 4 portions",
      variant: "primary",
      pressed: false,
      check: false,
    });
  });

  it("removes a recipe in the list with the servings shown", () => {
    expect(selectionButton(4, 4)).toEqual({
      action: "remove",
      label: "Dans la liste · 4 portions",
      variant: "secondary",
      pressed: true,
      check: true,
    });
  });

  it("updates a recipe in the list with other servings", () => {
    expect(selectionButton(4, 6)).toEqual({
      action: "update",
      label: "Mettre à jour · 6 portions",
      variant: "primary",
      pressed: false,
      check: false,
    });
  });

  it("says portion in the singular for one", () => {
    expect(selectionButton(undefined, 1).label).toBe("Ajouter à la liste · 1 portion");
  });
});

describe("labels", () => {
  it("counts recipes", () => {
    expect(recipesLabel(1)).toBe("1 recette");
    expect(recipesLabel(3)).toBe("3 recettes");
    expect(badgeLabel(1)).toBe("1 recette sélectionnée");
    expect(badgeLabel(3)).toBe("3 recettes sélectionnées");
  });
});

describe("list helpers", () => {
  it("finds the servings of a selected recipe", () => {
    expect(selectedServings(list([[3, 2]]), 3)).toBe(2);
    expect(selectedServings(list([[3, 2]]), 4)).toBeUndefined();
    expect(selectedServings(null, 3)).toBeUndefined();
  });

  it("can send only when the server's text is not empty", () => {
    expect(canSend(list([], ""))).toBe(false);
    expect(canSend(list([], "Riz — 300 g"))).toBe(true);
  });

  it("patches a list without changing the original", () => {
    const l = list([
      [1, 2],
      [2, 4],
    ]);
    const added = withRecipe(l, { recipeId: 3, title: "C", servings: 1 });
    expect(added.recipes.map((r) => r.recipeId)).toEqual([1, 2, 3]);
    const updated = withRecipe(l, { recipeId: 1, title: "Recette 1", servings: 6 });
    expect(updated.recipes.map((r) => [r.recipeId, r.servings])).toEqual([
      [1, 6],
      [2, 4],
    ]);
    expect(withoutRecipe(l, 1).recipes.map((r) => r.recipeId)).toEqual([2]);
    expect(withChecked(l, 2, true).pantry[0]?.checked).toBe(true);
    expect(withChecked(l, 1, false).toBuy[0]?.checked).toBe(false);
    expect(withoutExtra(l, 7).extras).toEqual([]);
    expect(l.recipes).toHaveLength(2);
    expect(l.pantry[0]?.checked).toBe(false);
  });
});

describe("createSelection", () => {
  it("loads the list", async () => {
    const store = createSelection(async () => list([[1, 2]]));
    await store.refresh();
    expect(store.get().list?.recipes).toHaveLength(1);
    expect(store.get().failed).toBe(false);
  });

  it("marks a failed first load", async () => {
    const store = createSelection(async () => {
      throw new ApiError(0, "network", "Impossible de joindre le serveur. Réessaie.");
    });
    await store.refresh();
    expect(store.get()).toMatchObject({ list: null, failed: true });
  });

  it("shows the optimistic list, then the server's answer", async () => {
    const store = createSelection(async () => list());
    await store.refresh();
    const answer = deferred<ShoppingList>();
    const done = store.write(() => answer.promise, {
      optimistic: (l) => withRecipe(l, { recipeId: 5, title: "E", servings: 2 }),
    });
    expect(store.get().list?.recipes.map((r) => r.recipeId)).toEqual([5]);
    answer.resolve(list([[5, 2]], "Riz — 300 g"));
    expect(await done).toEqual({ ok: true });
    expect(store.get().list?.exportText).toBe("Riz — 300 g");
  });

  it("is pending while a write is in flight, so the stale export text is not sent", async () => {
    const store = createSelection(async () => list([], "Riz — 300 g"));
    await store.refresh();
    expect(store.get().pending).toBe(false);
    const first = deferred<ShoppingList>();
    const second = deferred<ShoppingList>();
    const one = store.write(() => first.promise);
    const two = store.write(() => second.promise);
    expect(store.get().pending).toBe(true);
    first.resolve(list([], "old"));
    await one;
    expect(store.get().pending).toBe(true);
    second.reject(new ApiError(0, "network", "Impossible de joindre le serveur. Réessaie."));
    await two;
    expect(store.get().pending).toBe(false);
  });

  it("keeps only the answer of the last request (last answer wins)", async () => {
    const store = createSelection(async () => list([[1, 2]]));
    await store.refresh();
    const first = deferred<ShoppingList>();
    const second = deferred<ShoppingList>();
    const a = store.write(() => first.promise);
    const b = store.write(() => second.promise);
    second.resolve(list([[1, 4]]));
    await b;
    // The older request answers last: its list must not replace the newer one.
    first.resolve(list([[1, 3]]));
    await a;
    expect(selectedServings(store.get().list, 1)).toBe(4);
  });

  it("goes back to the list before the write when it fails, and shows the message", async () => {
    const load = vi.fn(async () => list([[1, 2]]));
    const store = createSelection(load);
    await store.refresh();
    const before = store.get().list;
    const result = await store.write(
      async () => {
        throw new ApiError(422, "invalid_servings", "Le nombre de portions va de 1 à 50.");
      },
      { optimistic: (l) => withRecipe(l, { recipeId: 1, title: "Recette 1", servings: 51 }) },
    );
    expect(result.ok).toBe(false);
    expect(store.get().list).toEqual(before);
    expect(store.get().error).toBe("Le nombre de portions va de 1 à 50.");
    // And the server's list is loaded again, to show what was really saved.
    expect(load).toHaveBeenCalledTimes(2);
  });

  it("ignores the failure of an older request", async () => {
    const store = createSelection(async () => list());
    await store.refresh();
    const first = deferred<ShoppingList>();
    const a = store.write(() => first.promise);
    await store.write(async () => list([[2, 2]]));
    first.reject(new ApiError(0, "network", "Impossible de joindre le serveur. Réessaie."));
    await a;
    expect(store.get().list?.recipes.map((r) => r.recipeId)).toEqual([2]);
    expect(store.get().error).toBeNull();
  });

  it("reloads without an error when the list was out of date (404)", async () => {
    const load = vi
      .fn<() => Promise<ShoppingList>>()
      .mockResolvedValueOnce(list([[1, 2]]))
      .mockResolvedValueOnce(list());
    const store = createSelection(load);
    await store.refresh();
    await store.write(async () => {
      throw new ApiError(404, "not_found", "Introuvable.");
    });
    await vi.waitFor(() => expect(store.get().list?.recipes).toEqual([]));
    expect(store.get().error).toBeNull();
  });

  it("lets the caller show the error itself", async () => {
    const store = createSelection(async () => list());
    await store.refresh();
    const result = await store.write(
      async () => {
        throw new ApiError(422, "invalid_extra", "Un article fait de 1 à 80 caractères.");
      },
      { report: false },
    );
    expect(result).toMatchObject({ ok: false, error: { code: "invalid_extra" } });
    expect(store.get().error).toBeNull();
  });

  it("does not reload while a write is in flight", async () => {
    const load = vi.fn(async () => list());
    const store = createSelection(load);
    await store.refresh();
    const answer = deferred<ShoppingList>();
    const done = store.write(() => answer.promise);
    await store.refresh();
    expect(load).toHaveBeenCalledTimes(1);
    answer.resolve(list([[3, 1]]));
    await done;
    expect(store.get().list?.recipes).toHaveLength(1);
  });

  it("drops a reload answered after a newer write", async () => {
    const reload = deferred<ShoppingList>();
    const load = vi
      .fn<() => Promise<ShoppingList>>()
      .mockResolvedValueOnce(list())
      .mockReturnValueOnce(reload.promise);
    const store = createSelection(load);
    await store.refresh();
    const pending = store.refresh();
    await store.write(async () => list([[9, 2]]));
    reload.resolve(list());
    await pending;
    expect(store.get().list?.recipes.map((r) => r.recipeId)).toEqual([9]);
  });

  it("notifies the subscribers", async () => {
    const store = createSelection(async () => list());
    const listener = vi.fn();
    const unsubscribe = store.subscribe(listener);
    await store.refresh();
    expect(listener).toHaveBeenCalled();
    unsubscribe();
    listener.mockClear();
    await store.refresh();
    expect(listener).not.toHaveBeenCalled();
  });
});
