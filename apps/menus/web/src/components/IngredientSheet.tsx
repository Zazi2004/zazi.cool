import { useRef, useState, type FormEvent, type KeyboardEvent } from "react";
import { ApiError, createIngredient } from "../api";
import { fold } from "../lib/fold";
import { parseQuantity, quantityText, units } from "../lib/quantity";
import type { FormLine } from "../lib/recipeForm";
import { suggest } from "../lib/suggest";
import type { Ingredient, Unit } from "../types";
import { Button } from "./Button";
import { Combobox, type ComboOption } from "./Combobox";
import { ErrorBanner } from "./ErrorBanner";
import { Sheet } from "./Sheet";
import { TextField } from "./TextField";
import styles from "./IngredientSheet.module.css";

const chooseIngredient = "Choisis un ingrédient dans la liste, ou crée-le.";
const createFailed = "Impossible de créer l’ingrédient. Réessaie.";

interface IngredientSheetProps {
  line: FormLine;
  /** 1-based, for the title « Ligne 2 ». */
  number: number;
  /** The catalogue, for the autocompletion. */
  ingredients: readonly Ingredient[];
  /** An ingredient created from the sheet, to add to the catalogue of the page. */
  onCreated: (ingredient: Ingredient) => void;
  onSave: (line: FormLine) => void;
  onRemove: () => void;
  /** The sheet closed, whatever the way (after onSave or onRemove too). */
  onClose: () => void;
}

function Icon({ d }: { d: string }) {
  return (
    <svg
      width="20"
      height="20"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2.6"
      strokeLinecap="square"
      strokeLinejoin="miter"
      aria-hidden="true"
    >
      <path d={d} />
    </svg>
  );
}

/**
 * Sheet of one ingredient line (DESIGN §5): quantity (typed as 1/2 or 1,5), unit (3 × 3
 * radio grid), ingredient (combobox over the catalogue, « Créer « … » » when it is
 * missing) and note. Nothing changes in the form until « Valider ».
 */
export function IngredientSheet({
  line,
  number,
  ingredients,
  onCreated,
  onSave,
  onRemove,
  onClose,
}: IngredientSheetProps) {
  const dialog = useRef<HTMLDialogElement | null>(null);
  const [quantity, setQuantity] = useState(quantityText(line.quantity));
  const [quantityError, setQuantityError] = useState<string | null>(null);
  const [unit, setUnit] = useState<Unit>(line.unit);
  const [query, setQuery] = useState(line.name);
  const [chosen, setChosen] = useState<{ id: number; name: string } | null>(
    line.ingredientId === null ? null : { id: line.ingredientId, name: line.name },
  );
  const [ingredientError, setIngredientError] = useState<string | null>(null);
  const [creating, setCreating] = useState(false);
  const [note, setNote] = useState(line.note);

  const names = ingredients.map((i) => i.name);
  const { matches, create } = suggest(
    names,
    chosen && fold(query) === fold(chosen.name) ? "" : query,
  );
  const options: ComboOption[] = [
    ...matches.map((m) => ({ key: `m-${fold(m)}`, label: m })),
    ...(create ? [{ key: "create", label: `Créer « ${create} »`, create: true }] : []),
  ];

  function choose(ingredient: { id: number; name: string }) {
    setChosen(ingredient);
    setQuery(ingredient.name);
    setIngredientError(null);
  }

  async function pick(option: ComboOption) {
    if (!option.create) {
      const found = ingredients.find((i) => i.name === option.label);
      if (found) choose(found);
      return;
    }
    if (!create) return;
    setCreating(true);
    setIngredientError(null);
    try {
      // On 409 the API gives back the existing ingredient (CA6): it is selected.
      const ingredient = await createIngredient(create);
      onCreated(ingredient);
      choose(ingredient);
    } catch (e) {
      setIngredientError(
        e instanceof ApiError && e.status !== 0 && e.status < 500 ? e.message : createFailed,
      );
    } finally {
      setCreating(false);
    }
  }

  function submit(e: FormEvent) {
    e.preventDefault();
    const parsed = parseQuantity(quantity);
    setQuantityError(parsed.ok ? null : parsed.error);
    // A name typed in full, without picking it in the list, still selects it.
    const ingredient =
      chosen && fold(query) === fold(chosen.name)
        ? chosen
        : (ingredients.find((i) => fold(i.name) === fold(query)) ?? null);
    setIngredientError(ingredient ? null : chooseIngredient);
    if (!parsed.ok || !ingredient) return;
    onSave({
      ...line,
      ingredientId: ingredient.id,
      name: ingredient.name,
      quantity: parsed.value,
      unit,
      note: note.trim(),
    });
    dialog.current?.close();
  }

  function remove() {
    onRemove();
    dialog.current?.close();
  }

  // Radio group: one tab stop, the arrows move the selection (as native radios do).
  function onUnitKey(e: KeyboardEvent<HTMLDivElement>) {
    const delta = { ArrowRight: 1, ArrowDown: 3, ArrowLeft: -1, ArrowUp: -3 }[e.key];
    if (delta === undefined) return;
    e.preventDefault();
    const index = units.findIndex((u) => u.code === unit);
    const next = units[(index + delta + units.length) % units.length];
    if (!next) return;
    setUnit(next.code);
    e.currentTarget.querySelector<HTMLButtonElement>(`[data-unit="${next.code}"]`)?.focus();
  }

  return (
    <Sheet open onClose={onClose} title={`Ligne ${number}`} closeLabel="Fermer" dialogRef={dialog}>
      <form className={styles.form} onSubmit={submit} noValidate>
        <TextField
          className={styles.quantity}
          label="Quantité"
          hint="ex. 1/2 ou 1,5"
          data-autofocus
          inputMode="decimal"
          autoComplete="off"
          value={quantity}
          error={quantityError}
          onChange={(e) => setQuantity(e.target.value)}
        />

        <div className={styles.group}>
          <span id={`unit-${line.key}`} className={styles.label}>
            Unité
          </span>
          <div
            role="radiogroup"
            aria-labelledby={`unit-${line.key}`}
            className={styles.units}
            onKeyDown={onUnitKey}
          >
            {units.map((u) => (
              <button
                key={u.code}
                type="button"
                role="radio"
                data-unit={u.code}
                aria-checked={u.code === unit}
                tabIndex={u.code === unit ? 0 : -1}
                className={styles.unit}
                onClick={() => setUnit(u.code)}
              >
                {u.label}
              </button>
            ))}
          </div>
        </div>

        <div className={styles.group}>
          <label htmlFor={`ingredient-${line.key}`} className={styles.label}>
            Ingrédient
          </label>
          <Combobox
            id={`ingredient-${line.key}`}
            className={styles.combo}
            listLabel="Ingrédients existants"
            autoHighlight
            value={query}
            onChange={(text) => {
              setQuery(text);
              setIngredientError(null);
            }}
            options={options}
            onPick={(o) => void pick(o)}
            maxLength={60}
            aria-busy={creating || undefined}
            aria-invalid={ingredientError ? true : undefined}
            aria-describedby={ingredientError ? `ingredient-${line.key}-error` : undefined}
          />
          {ingredientError && (
            <ErrorBanner id={`ingredient-${line.key}-error`}>{ingredientError}</ErrorBanner>
          )}
        </div>

        <TextField
          label="Note"
          placeholder="facultatif"
          maxLength={80}
          value={note}
          onChange={(e) => setNote(e.target.value)}
        />

        <div className={styles.actions}>
          <Button
            variant="secondary"
            size="md"
            icon={<Icon d="M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13" />}
            onClick={remove}
          >
            Supprimer
          </Button>
          <Button type="submit" size="md" icon={<Icon d="M5 12l5 5L20 7" />} disabled={creating}>
            Valider
          </Button>
        </div>
      </form>
    </Sheet>
  );
}
