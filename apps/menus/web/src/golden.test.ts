import { describe, expect, it } from "vitest";
import ingredientGolden from "./golden/ingredient.json";
import ingredientListGolden from "./golden/ingredient-list.json";
import photoGolden from "./golden/photo.json";
import recipeGolden from "./golden/recipe.json";
import recipeListGolden from "./golden/recipe-list.json";
import sessionGolden from "./golden/session.json";
import shoppingListGolden from "./golden/shopping-list.json";
import type {
  Ingredient,
  PhotoUpload,
  Recipe,
  RecipeLine,
  RecipeSummary,
  Session,
  ShoppingItem,
  ShoppingList,
} from "./types";

// JSON imports widen string literals to `string`; this maps a type to that widened shape
// so the golden files can be checked against the real types with `satisfies`.
type Widen<T> = T extends string
  ? string
  : T extends number
    ? number
    : T extends boolean
      ? boolean
      : T extends null
        ? null
        : T extends readonly (infer U)[]
          ? Widen<U>[]
          : { [K in keyof T]: Widen<T[K]> };

// Same keys on both sides: `satisfies` alone would accept a field the type lacks.
type SameKeys<A, B> = [keyof A] extends [keyof B]
  ? [keyof B] extends [keyof A]
    ? true
    : never
  : never;
const same = <A, B>(_: SameKeys<A, B>) => undefined;

const session = sessionGolden satisfies Widen<Session>;
same<typeof sessionGolden, Session>(true);

const ingredient = ingredientGolden satisfies Widen<Ingredient>;
same<typeof ingredientGolden, Ingredient>(true);

const ingredientList = ingredientListGolden satisfies Widen<Ingredient[]>;
same<(typeof ingredientListGolden)[number], Ingredient>(true);

const recipe = recipeGolden satisfies Widen<Recipe>;
same<typeof recipeGolden, Recipe>(true);
same<(typeof recipeGolden.ingredients)[number], RecipeLine>(true);
same<typeof recipeGolden.macros, Recipe["macros"]>(true);

const recipeList = recipeListGolden satisfies Widen<RecipeSummary[]>;
same<(typeof recipeListGolden)[number], RecipeSummary>(true);

const shoppingList = shoppingListGolden satisfies Widen<ShoppingList>;
same<typeof shoppingListGolden, ShoppingList>(true);
same<(typeof shoppingListGolden.toBuy)[number], ShoppingItem>(true);
same<(typeof shoppingListGolden.pantry)[number], ShoppingItem>(true);
same<(typeof shoppingListGolden.recipes)[number], ShoppingList["recipes"][number]>(true);
same<(typeof shoppingListGolden.extras)[number], ShoppingList["extras"][number]>(true);

const photo = photoGolden satisfies Widen<PhotoUpload>;
same<typeof photoGolden, PhotoUpload>(true);

// The checks above are compile-time (tsc runs before vitest in `npm test`); these make
// sure the files are loaded and carry what the screens rely on.
describe("golden files", () => {
  it("Session", () => {
    expect(session.authenticated).toBe(true);
  });

  it("Ingredient", () => {
    expect(ingredient).toEqual({ id: 1, name: "Lait de coco", pantry: false, usedBy: 0 });
  });

  it("Ingredient[]", () => {
    expect(ingredientList.map((i) => i.name)).toEqual(["Cumin", "Échalote", "oignon"]);
    expect(ingredientList[0]).toMatchObject({ pantry: true, usedBy: 1 });
  });

  it("Recipe", () => {
    expect(recipe.shownServings).toBe(6);
    expect(recipe.ingredients.map((l) => l.display)).toEqual([
      "300 g",
      "2 pièces",
      "1,5 c. à soupe",
      "",
    ]);
    expect(recipe.ingredients.at(-1)).toMatchObject({ quantity: null, unit: null });
  });

  it("RecipeSummary[]", () => {
    expect(recipeList.map((r) => r.title)).toEqual(["Curry de lentilles", "Gratin dauphinois"]);
    expect(recipeList[1]?.tags).toEqual([]);
  });

  it("ShoppingList", () => {
    expect(shoppingList.toBuy.map((i) => [i.name, i.display, i.checked])).toEqual([
      ["Lentilles corail", "200 g", true],
      ["Oignon", "3 pièces", true],
      ["Riz", "300 g", false],
    ]);
    expect(shoppingList.pantry.map((i) => i.checked)).toEqual([false, true]);
    expect(shoppingList.exportText.split("\n")).toEqual([
      "Lentilles corail — 200 g",
      "Oignon — 3 pièces",
      "Sel",
      "Papier toilette",
    ]);
    expect(shoppingList.shortcutUrl).toMatch(
      /^shortcuts:\/\/run-shortcut\?name=Courses%20zazi&input=text&text=Lentilles%20corail%20%E2%80%94%20200%20g%0A/,
    );
  });

  it("PhotoUpload", () => {
    expect(photo).toEqual({ id: 1 });
  });
});
