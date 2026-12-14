import type { Macros, Recipe, RecipeInput, Unit } from "../types";
import { fold } from "./fold";

// State of the recipe form (T8) and its conversion to the body of POST / PUT
// /api/recipes. The rules (bounds, decimals, units) are Go's: the form only checks the
// title locally, to answer at once, and shows the 422 message of the server otherwise.

export const MAX_TAGS = 10;
export const titleMissing = "Donne un titre à la recette.";
export const macroFormatError = "Saisis un nombre, par exemple 12 ou 12,5.";

export interface FormLine {
  /** Local key of the row, stable while it moves. */
  key: string;
  ingredientId: number | null;
  name: string;
  quantity: number | null;
  /** Kept while the quantity is empty, so it comes back if one is typed again. */
  unit: Unit;
  note: string;
}

export interface FormStep {
  key: string;
  text: string;
}

export type MacroKey = keyof Macros;

export interface RecipeForm {
  title: string;
  servings: number;
  tags: string[];
  lines: FormLine[];
  steps: FormStep[];
  /** As typed: « 12,5 », or empty. */
  macros: Record<MacroKey, string>;
}

let lastKey = 0;
/** A key unique in the page, for React lists. */
export function newKey(): string {
  lastKey += 1;
  return `k${lastKey}`;
}

export function emptyLine(): FormLine {
  return { key: newKey(), ingredientId: null, name: "", quantity: null, unit: "piece", note: "" };
}

export function emptyForm(): RecipeForm {
  return {
    title: "",
    servings: 4,
    tags: [],
    lines: [],
    steps: [],
    macros: { kcal: "", protein: "", carbs: "", fat: "" },
  };
}

const macroNumber = new Intl.NumberFormat("fr-FR", {
  maximumFractionDigits: 1,
  useGrouping: false,
});

function macroText(value: number | null): string {
  return value === null ? "" : macroNumber.format(value);
}

/** The form of an existing recipe (edit), at its base servings. */
export function formFromRecipe(recipe: Recipe): RecipeForm {
  return {
    title: recipe.title,
    servings: recipe.servings,
    tags: [...recipe.tags],
    lines: recipe.ingredients.map((l) => ({
      key: newKey(),
      ingredientId: l.ingredientId,
      name: l.name,
      quantity: l.quantity,
      unit: l.unit ?? "piece",
      note: l.note,
    })),
    steps: recipe.steps.map((text) => ({ key: newKey(), text })),
    macros: {
      kcal: macroText(recipe.macros.kcal),
      protein: macroText(recipe.macros.protein),
      carbs: macroText(recipe.macros.carbs),
      fat: macroText(recipe.macros.fat),
    },
  };
}

/** A macro as typed: empty → null, « 12,5 » or « 12.5 » → 12.5, anything else → NaN. */
export function parseMacro(text: string): number | null {
  const t = text.trim();
  if (t === "") return null;
  return /^\d+(?:[.,]\d+)?$/.test(t) ? Number(t.replace(",", ".")) : Number.NaN;
}

export type ToInput =
  { ok: true; input: RecipeInput } | { ok: false; field: FormField; message: string };

/**
 * The body to send. Lines keep the order shown (their position); a line without
 * quantity has no unit; blank steps are dropped (an empty « Ajouter une étape » left
 * as is). Rows without ingredient never reach here: the sheet removes them.
 */
export function toInput(form: RecipeForm, photoId: number | null = null): ToInput {
  if (form.title.trim() === "") return { ok: false, field: "title", message: titleMissing };
  const macros = {} as Macros;
  for (const key of ["kcal", "protein", "carbs", "fat"] as const) {
    const value = parseMacro(form.macros[key]);
    if (Number.isNaN(value)) return { ok: false, field: "macros", message: macroFormatError };
    macros[key] = value;
  }
  return {
    ok: true,
    input: {
      title: form.title,
      servings: form.servings,
      tags: form.tags,
      photoId,
      ingredients: form.lines
        .filter((l) => l.ingredientId !== null)
        .map((l) => ({
          ingredientId: l.ingredientId as number,
          quantity: l.quantity,
          unit: l.quantity === null ? null : l.unit,
          note: l.note,
        })),
      steps: form.steps.map((s) => s.text).filter((t) => t.trim() !== ""),
      macros,
    },
  };
}

/** What a form would save, without the local keys: two forms are equal when it is. */
function comparable(form: RecipeForm): string {
  return JSON.stringify({
    title: form.title,
    servings: form.servings,
    tags: form.tags,
    lines: form.lines.map(({ ingredientId, quantity, unit, note }) => ({
      ingredientId,
      quantity,
      unit: quantity === null ? null : unit,
      note,
    })),
    steps: form.steps.map((s) => s.text),
    macros: form.macros,
  });
}

/** Whether leaving would lose something: the form differs from the one loaded. */
export function isModified(form: RecipeForm, initial: RecipeForm): boolean {
  return comparable(form) !== comparable(initial);
}

/** The list with the item at `index` moved by `delta` (−1 up, +1 down); unchanged at the ends. */
export function move<T>(list: readonly T[], index: number, delta: -1 | 1): T[] {
  const to = index + delta;
  if (index < 0 || index >= list.length || to < 0 || to >= list.length) return [...list];
  const next = [...list];
  const [item] = next.splice(index, 1);
  next.splice(to, 0, item as T);
  return next;
}

/** Adds a tag unless it is empty, already there (same key) or over the limit. */
export function addTag(tags: readonly string[], tag: string): string[] {
  const t = tag.trim().replace(/\s+/g, " ");
  if (t === "" || tags.length >= MAX_TAGS || tags.some((x) => fold(x) === fold(t)))
    return [...tags];
  return [...tags, t];
}

export type FormField =
  "title" | "servings" | "tags" | "ingredients" | "steps" | "macros" | "general";

/**
 * The field a 422 message of the server belongs to, to show it under that field. The
 * messages are those of `Input.Validate` (internal/recipe/recipe.go); an unknown one
 * goes above the save button.
 */
export function fieldOf(message: string): FormField {
  if (/^Ligne \d+ :|ingrédient/i.test(message)) return "ingredients";
  if (/étape/i.test(message)) return "steps";
  if (/étiquette/i.test(message)) return "tags";
  if (/titre/i.test(message)) return "title";
  if (/portions/i.test(message)) return "servings";
  if (/macros/i.test(message)) return "macros";
  return "general";
}
