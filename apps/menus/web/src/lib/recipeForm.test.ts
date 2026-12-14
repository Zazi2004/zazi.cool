import { describe, expect, it } from "vitest";
import recipeGolden from "../golden/recipe.json";
import type { Recipe } from "../types";
import {
  MAX_TAGS,
  addTag,
  emptyForm,
  fieldOf,
  formFromRecipe,
  isModified,
  macroFormatError,
  move,
  parseMacro,
  titleMissing,
  toInput,
  type RecipeForm,
} from "./recipeForm";

const recipe = recipeGolden as Recipe;

function curry(): RecipeForm {
  return formFromRecipe(recipe);
}

describe("toInput", () => {
  it("turns a loaded recipe back into the same body", () => {
    const result = toInput(curry());
    expect(result).toEqual({
      ok: true,
      input: {
        title: recipe.title,
        servings: recipe.servings,
        tags: recipe.tags,
        photoId: null,
        ingredients: recipe.ingredients.map((l) => ({
          ingredientId: l.ingredientId,
          quantity: l.quantity,
          unit: l.unit,
          note: l.note,
        })),
        steps: recipe.steps,
        macros: recipe.macros,
      },
    });
  });

  it("sends no unit for a line without quantity", () => {
    const form = curry();
    form.lines[0] = { ...form.lines[0]!, quantity: null, unit: "g" };
    const result = toInput(form);
    expect(result.ok && result.input.ingredients[0]).toMatchObject({ quantity: null, unit: null });
  });

  it("keeps the lines and steps in the order shown (positions)", () => {
    const form = curry();
    form.lines = move(form.lines, 2, -1);
    form.steps = move(form.steps, 0, 1);
    const result = toInput(form);
    expect(result.ok && result.input.ingredients.map((l) => l.ingredientId)).toEqual([1, 3, 2, 4]);
    expect(result.ok && result.input.steps).toEqual([recipe.steps[1], recipe.steps[0]]);
  });

  it("drops blank steps and rows without ingredient", () => {
    const form = curry();
    form.steps.push({ key: "x", text: "   " });
    form.lines.push({
      key: "y",
      ingredientId: null,
      name: "",
      quantity: null,
      unit: "piece",
      note: "",
    });
    const result = toInput(form);
    expect(result.ok && result.input.steps).toEqual(recipe.steps);
    expect(result.ok && result.input.ingredients).toHaveLength(recipe.ingredients.length);
  });

  it("refuses an empty title at once", () => {
    expect(toInput({ ...curry(), title: "  " })).toEqual({
      ok: false,
      field: "title",
      message: titleMissing,
    });
  });

  it("reads the macros with a decimal comma, and refuses text", () => {
    const form = curry();
    form.macros = { kcal: "420", protein: "22,5", carbs: "", fat: "0" };
    const result = toInput(form);
    expect(result.ok && result.input.macros).toEqual({
      kcal: 420,
      protein: 22.5,
      carbs: null,
      fat: 0,
    });
    form.macros.fat = "beaucoup";
    expect(toInput(form)).toEqual({ ok: false, field: "macros", message: macroFormatError });
  });
});

describe("parseMacro", () => {
  it.each([
    ["", null],
    [" 12 ", 12],
    ["12,5", 12.5],
    ["12.5", 12.5],
    ["-1", Number.NaN],
    ["1/2", Number.NaN],
  ])("%j → %s", (text, want) => {
    expect(parseMacro(text)).toEqual(want);
  });
});

describe("formFromRecipe", () => {
  it("writes the stored macros with a decimal comma", () => {
    expect(curry().macros).toEqual({ kcal: "450", protein: "22,5", carbs: "", fat: "" });
  });

  it("gives every row a different key", () => {
    const keys = curry().lines.map((l) => l.key);
    expect(new Set(keys).size).toBe(keys.length);
  });
});

describe("isModified", () => {
  it("is false for the form as loaded, and for a reloaded copy (new keys)", () => {
    const initial = curry();
    expect(isModified(initial, initial)).toBe(false);
    expect(isModified(curry(), initial)).toBe(false);
  });

  it("is false for a new empty recipe", () => {
    expect(isModified(emptyForm(), emptyForm())).toBe(false);
  });

  it.each<[string, (f: RecipeForm) => void]>([
    ["title", (f) => (f.title += "!")],
    ["servings", (f) => (f.servings += 1)],
    ["tag removed", (f) => f.tags.pop()],
    ["line moved", (f) => (f.lines = move(f.lines, 0, 1))],
    ["note", (f) => (f.lines[1]!.note = "haché")],
    ["steps swapped", (f) => (f.steps = move(f.steps, 0, 1))],
    ["step added", (f) => f.steps.push({ key: "n", text: "" })],
    ["macro", (f) => (f.macros.carbs = "52")],
  ])("is true after a change: %s", (_, change) => {
    const initial = curry();
    const form = curry();
    change(form);
    expect(isModified(form, initial)).toBe(true);
  });

  it("ignores the unit kept on a line without quantity", () => {
    const initial = curry();
    const form = curry();
    form.lines[3]!.unit = "kg";
    expect(isModified(form, initial)).toBe(false);
  });
});

describe("move", () => {
  it("moves up and down, and leaves the ends alone", () => {
    expect(move(["a", "b", "c"], 1, -1)).toEqual(["b", "a", "c"]);
    expect(move(["a", "b", "c"], 1, 1)).toEqual(["a", "c", "b"]);
    expect(move(["a", "b", "c"], 0, -1)).toEqual(["a", "b", "c"]);
    expect(move(["a", "b", "c"], 2, 1)).toEqual(["a", "b", "c"]);
  });
});

describe("addTag", () => {
  it("adds a new tag with its spaces normalised", () => {
    expect(addTag(["végé"], "  plat   du jour ")).toEqual(["végé", "plat du jour"]);
  });

  it("ignores an empty tag or one already there without case nor accents", () => {
    expect(addTag(["végé"], "  ")).toEqual(["végé"]);
    expect(addTag(["végé"], "VEGE")).toEqual(["végé"]);
  });

  it(`stops at ${MAX_TAGS}`, () => {
    const tags = Array.from({ length: MAX_TAGS }, (_, i) => `t${i}`);
    expect(addTag(tags, "encore")).toEqual(tags);
  });
});

// The messages of Input.Validate (internal/recipe/recipe.go), each under its field.
describe("fieldOf", () => {
  it.each([
    ["Donne un titre à la recette.", "title"],
    ["Le titre fait au plus 120 caractères.", "title"],
    ["Le nombre de portions va de 1 à 50.", "servings"],
    ["Une recette a au plus 60 ingrédients.", "ingredients"],
    ["Ligne 2 : choisis un ingrédient.", "ingredients"],
    [
      "Ligne 3 : la quantité doit être positive, au plus 100000, avec 3 décimales au plus.",
      "ingredients",
    ],
    ["Ligne 1 : cet ingrédient n'existe pas.", "ingredients"],
    ["Ligne 4 : la note fait au plus 80 caractères.", "ingredients"],
    ["Une recette a au plus 40 étapes.", "steps"],
    ["L'étape 3 doit faire de 1 à 2000 caractères.", "steps"],
    ["Une étiquette fait de 1 à 30 caractères.", "tags"],
    ["Une recette a au plus 10 étiquettes.", "tags"],
    ["Les macros sont positives ou nulles, au plus 10000, avec 1 décimale au plus.", "macros"],
    ["Cette photo n'existe pas.", "general"],
  ] as const)("%j → %s", (message, field) => {
    expect(fieldOf(message)).toBe(field);
  });
});
