import { useCallback, useEffect, useId, useRef, useState, type FormEvent } from "react";
import {
  addExtra,
  ApiError,
  clearShopping,
  deleteExtra,
  selectRecipe,
  setItemChecked,
  unselectRecipe,
} from "../api";
import { Button } from "../components/Button";
import { CheckRow } from "../components/CheckRow";
import { ErrorBanner } from "../components/ErrorBanner";
import { IconButton } from "../components/IconButton";
import { Sheet } from "../components/Sheet";
import { ShortcutSheet } from "../components/ShortcutSheet";
import { Stepper } from "../components/Stepper";
import { Toast, type ToastMessage } from "../components/Toast";
import { shortcutName } from "../lib/shortcut";
import {
  canSend,
  selection,
  useSelection,
  withChecked,
  withoutExtra,
  withoutRecipe,
  withRecipe,
} from "../lib/selection";
import { followLink } from "../router";
import type { ShoppingItem, ShoppingList } from "../types";
import styles from "./ShoppingScreen.module.css";

const MIN_SERVINGS = 1;
const MAX_SERVINGS = 50;
const loadErrorMessage = "Impossible de charger la liste de courses.";
const fallbackMessage = "La liste de courses n'a pas été enregistrée. Réessaie.";

function Icon({ d, size = 20 }: { d: string; size?: number }) {
  return (
    <svg
      width={size}
      height={size}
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

const closePath = "M6 6l12 12M18 6L6 18";
const plusPath = "M12 5v14M5 12h14";
const trashPath = "M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13";
const sendPath = "M4 12l16-8-6 16-3-7z";
const arrowPath = "M5 12h14M13 6l6 6-6 6";

function messageOf(error: unknown): string {
  return error instanceof ApiError ? error.message : fallbackMessage;
}

/**
 * The « Courses » tab (spec §5 « Courses », DESIGN §4 « Courses »): the selected
 * recipes with their servings, the two lists to check, the free items and « Nouvelle
 * liste ». Every figure and every line comes from the server's ShoppingList (NF2); the
 * list is loaded again when the tab opens, since another device may have changed it
 * (CA12). « Envoyer vers Rappels » and « Copier la liste » use the server's shortcutUrl
 * and exportText as they are (T13, F8).
 */
export function ShoppingScreen() {
  const { list, failed, error, pending } = useSelection();
  const [confirming, setConfirming] = useState(false);
  const [clearing, setClearing] = useState(false);
  const [clearError, setClearError] = useState<string | null>(null);

  useEffect(() => {
    void selection.refresh();
  }, []);

  if (list === null) {
    if (!failed) return <div className={styles.screen} aria-busy="true" />;
    return (
      <div className={styles.screen}>
        <h1 className={styles.title}>Courses</h1>
        <div className={styles.loadError}>
          <ErrorBanner>{loadErrorMessage}</ErrorBanner>
          <Button variant="secondary" size="md" onClick={() => void selection.refresh()}>
            Réessayer
          </Button>
        </div>
      </div>
    );
  }

  async function confirmClear() {
    setClearing(true);
    setClearError(null);
    const result = await selection.write(clearShopping, { report: false });
    setClearing(false);
    if (result.ok) setConfirming(false);
    else setClearError(messageOf(result.error));
  }

  const empty = list.recipes.length === 0 && list.extras.length === 0;

  return (
    <div className={[styles.screen, !empty && styles.withActions].filter(Boolean).join(" ")}>
      <div className={styles.head}>
        <h1 className={styles.title}>Courses</h1>
        <button
          type="button"
          className={styles.newList}
          onClick={() => {
            setClearError(null);
            setConfirming(true);
          }}
        >
          Nouvelle liste
        </button>
      </div>

      {error && (
        <div className={styles.error}>
          <ErrorBanner>{error}</ErrorBanner>
        </div>
      )}

      {empty ? <EmptyState /> : <ListContent list={list} pending={pending} />}

      <Sheet
        open={confirming}
        onClose={() => setConfirming(false)}
        title="Commencer une nouvelle liste ?"
      >
        <p className={styles.muted}>
          Les recettes choisies, les cases cochées et les articles libres seront effacés.
        </p>
        {clearError && <ErrorBanner>{clearError}</ErrorBanner>}
        <Button icon={<Icon d={trashPath} />} fullWidth disabled={clearing} onClick={confirmClear}>
          Vider la liste
        </Button>
        <Button
          variant="secondary"
          fullWidth
          data-autofocus
          disabled={clearing}
          onClick={() => setConfirming(false)}
        >
          Annuler
        </Button>
      </Sheet>
    </div>
  );
}

function EmptyState() {
  return (
    <div className={styles.empty}>
      <h2 className={styles.emptyTitle}>Aucune recette choisie</h2>
      <p className={styles.emptyText}>
        Touche le bouton + sur les recettes de ton choix, dans l’onglet Recettes. Les ingrédients
        s’additionneront ici.
      </p>
      <a href="/" className={styles.choose} onClick={(e) => followLink(e, "/")}>
        Choisir des recettes
        <Icon d={arrowPath} />
      </a>
    </div>
  );
}

const copyFailed = "La copie n’a pas marché. Réessaie, ou envoie la liste vers Rappels.";

function ListContent({ list, pending }: { list: ShoppingList; pending: boolean }) {
  const [toast, setToast] = useState<ToastMessage | null>(null);
  const [copyError, setCopyError] = useState<string | null>(null);
  const [shortcutOpen, setShortcutOpen] = useState(false);
  const hideToast = useCallback(() => setToast(null), []);

  // Both read the list as the server last sent it; while a write is in flight the buttons
  // are disabled (pending), so what leaves the app is always Go's text (NF2).
  function send() {
    // Not window.open: an app added to the home screen cannot open a new window on iOS.
    window.location.href = list.shortcutUrl;
  }

  async function copy() {
    setCopyError(null);
    try {
      // Called right in the tap: Safari only grants the clipboard during a user gesture.
      // Undefined outside a secure context (plain http on another host than localhost).
      await navigator.clipboard.writeText(list.exportText);
      setToast((t) => ({ id: (t?.id ?? 0) + 1, text: "Liste copiée" }));
    } catch {
      setCopyError(copyFailed);
    }
  }

  function changeServings(recipe: ShoppingList["recipes"][number], servings: number) {
    // One request per tap; only the answer of the last one is applied (lib/selection).
    void selection.write(() => selectRecipe(recipe.recipeId, servings), {
      optimistic: (l) => withRecipe(l, { ...recipe, servings }),
    });
  }

  function removeRecipe(recipeId: number) {
    void selection.write(() => unselectRecipe(recipeId), {
      optimistic: (l) => withoutRecipe(l, recipeId),
    });
  }

  function check(item: ShoppingItem, checked: boolean) {
    void selection.write(() => setItemChecked(item.ingredientId, checked), {
      optimistic: (l) => withChecked(l, item.ingredientId, checked),
    });
  }

  function removeExtra(id: number) {
    void selection.write(() => deleteExtra(id), { optimistic: (l) => withoutExtra(l, id) });
  }

  const sendable = canSend(list);
  const ready = sendable && !pending;

  return (
    <>
      <div className={styles.content}>
        {list.recipes.length > 0 && (
          <section className={styles.section} aria-labelledby="chosen-title">
            <h2 id="chosen-title" className={styles.sectionTitle}>
              Recettes choisies
            </h2>
            <ul className={styles.recipes}>
              {list.recipes.map((recipe) => (
                <li key={recipe.recipeId} className={styles.recipe}>
                  <span className={styles.recipeTitle}>{recipe.title}</span>
                  <Stepper
                    label="Portions"
                    labelClassName="visually-hidden"
                    groupLabel={`Portions pour ${recipe.title}`}
                    unitLabel="portion"
                    value={recipe.servings}
                    min={MIN_SERVINGS}
                    max={MAX_SERVINGS}
                    onChange={(n) => changeServings(recipe, n)}
                  />
                  <IconButton
                    label={`Retirer « ${recipe.title} » de la liste`}
                    icon={<Icon d={closePath} />}
                    onClick={() => removeRecipe(recipe.recipeId)}
                  />
                </li>
              ))}
            </ul>
          </section>
        )}

        {list.toBuy.length > 0 && (
          <section className={styles.section} aria-labelledby="to-buy-title">
            <h2 id="to-buy-title" className={styles.sectionTitle}>
              À acheter
            </h2>
            <ItemList items={list.toBuy} onCheck={check} />
          </section>
        )}

        {list.pantry.length > 0 && (
          <section className={styles.section} aria-labelledby="pantry-title">
            <h2 id="pantry-title" className={styles.sectionTitle}>
              À vérifier dans le placard
            </h2>
            <p className={styles.hint}>Coche ce qu’il faut racheter.</p>
            <ItemList items={list.pantry} onCheck={check} />
          </section>
        )}

        <section className={styles.section} aria-labelledby="extras-title">
          <h2 id="extras-title" className={styles.sectionTitle}>
            Articles libres
          </h2>
          <ExtraForm />
          {list.extras.length > 0 && (
            <ul className={styles.items}>
              {list.extras.map((extra) => (
                <li key={extra.id} className={styles.extra}>
                  <span className={styles.extraBox} aria-hidden="true">
                    <Icon d="M5 12.5l4.5 4.5L19 7.5" size={18} />
                  </span>
                  <span className={styles.extraLabel}>{extra.label}</span>
                  <IconButton
                    label={`Supprimer « ${extra.label} »`}
                    icon={<Icon d={closePath} />}
                    onClick={() => removeExtra(extra.id)}
                  />
                </li>
              ))}
            </ul>
          )}
        </section>
      </div>

      <div className={styles.actions}>
        <Toast message={toast} onDone={hideToast} className={styles.toast} />
        {copyError && <ErrorBanner>{copyError}</ErrorBanner>}
        {!sendable && (
          <p className={styles.nothing}>
            <svg
              width="18"
              height="18"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="2.2"
              strokeLinecap="square"
              strokeLinejoin="miter"
              aria-hidden="true"
            >
              <circle cx="12" cy="12" r="9" />
              <path d="M12 11v5M12 8v.5" />
            </svg>
            Coche au moins un article pour envoyer la liste.
          </p>
        )}
        <Button
          fullWidth
          size="md"
          className={styles.send}
          disabled={!ready}
          icon={sendable ? <Icon d={sendPath} /> : undefined}
          onClick={send}
        >
          Envoyer vers Rappels
        </Button>
        <Button
          variant="secondary"
          fullWidth
          size="md"
          disabled={!ready}
          onClick={() => void copy()}
          icon={
            sendable ? (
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
                <rect x="8" y="8" width="12" height="12" />
                <path d="M4 16V4h12" />
              </svg>
            ) : undefined
          }
        >
          Copier la liste
        </Button>
        <button type="button" className={styles.shortcut} onClick={() => setShortcutOpen(true)}>
          Configurer le Raccourci
        </button>
      </div>

      <ShortcutSheet
        open={shortcutOpen}
        onClose={() => setShortcutOpen(false)}
        name={shortcutName(list.shortcutUrl)}
      />
    </>
  );
}

function ItemList({
  items,
  onCheck,
}: {
  items: ShoppingItem[];
  onCheck: (item: ShoppingItem, checked: boolean) => void;
}) {
  return (
    <ul className={styles.items}>
      {items.map((item) => (
        <li key={item.ingredientId} className={styles.item}>
          <CheckRow
            label={item.name}
            detail={item.display}
            checked={item.checked}
            onChange={(checked) => onCheck(item, checked)}
          />
        </li>
      ))}
    </ul>
  );
}

/** The field of the free items: the text is kept until the server has saved it. */
function ExtraForm() {
  const [label, setLabel] = useState("");
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const input = useRef<HTMLInputElement>(null);
  const id = useId();
  const errorId = `${id}-error`;

  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (saving) return;
    setSaving(true);
    setError(null);
    const result = await selection.write(() => addExtra(label), { report: false });
    setSaving(false);
    if (result.ok) setLabel("");
    else setError(messageOf(result.error));
    input.current?.focus();
  }

  return (
    <form className={styles.extraForm} onSubmit={submit}>
      <div className={styles.extraRow}>
        <label htmlFor={id} className="visually-hidden">
          Ajouter un article
        </label>
        <input
          ref={input}
          id={id}
          type="text"
          className={styles.extraInput}
          placeholder="Ajouter un article"
          enterKeyHint="done"
          value={label}
          aria-invalid={error ? true : undefined}
          aria-describedby={error ? errorId : undefined}
          onChange={(e) => setLabel(e.target.value)}
        />
        <IconButton
          type="submit"
          variant="outline"
          className={styles.extraAdd}
          label="Ajouter l’article"
          icon={<Icon d={plusPath} />}
          disabled={saving}
        />
      </div>
      {error && <ErrorBanner id={errorId}>{error}</ErrorBanner>}
    </form>
  );
}
