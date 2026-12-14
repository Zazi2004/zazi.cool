import { useEffect, useRef, useState, type FormEvent, type KeyboardEvent } from "react";
import { ApiError, deleteIngredient, listIngredients, updateIngredient } from "../api";
import { Button } from "../components/Button";
import { ErrorBanner } from "../components/ErrorBanner";
import { SearchField } from "../components/SearchField";
import { Switch } from "../components/Switch";
import { search, sections, usageLabel } from "../lib/ingredients";
import type { Ingredient } from "../types";
import styles from "./IngredientsScreen.module.css";

const loadErrorMessage = "Impossible de charger les ingrédients.";

function messageOf(e: unknown): string {
  return e instanceof ApiError ? e.message : "Une erreur est survenue. Réessaie.";
}

/**
 * The ingredient catalogue (spec §5, DESIGN §4 « Ingrédients »): alphabetical list with
 * section letters, local search, « Placard » switch for a used ingredient and
 * « Supprimer » for an unused one, renaming in place. The sign-out link of T1 stays at
 * the bottom until the design gives it a place.
 */
export function IngredientsScreen({ onSignOut }: { onSignOut: () => void }) {
  const [list, setList] = useState<Ingredient[] | null>(null);
  const [loadFailed, setLoadFailed] = useState(false);
  const [query, setQuery] = useState("");
  const [renamingId, setRenamingId] = useState<number | null>(null);
  // Ids whose switch or deletion is waiting for the server.
  const [pending, setPending] = useState<ReadonlySet<number>>(new Set());
  const [actionError, setActionError] = useState<string | null>(null);
  // The name button to focus after a rename closes (keyboard users stay in place).
  const [focusId, setFocusId] = useState<number | null>(null);
  const nameButtons = useRef(new Map<number, HTMLButtonElement>());
  const title = useRef<HTMLHeadingElement>(null);

  async function reload() {
    try {
      setList(await listIngredients());
      setLoadFailed(false);
    } catch {
      setLoadFailed(true);
    }
  }

  useEffect(() => {
    let current = true;
    listIngredients().then(
      (items) => current && setList(items),
      () => current && setLoadFailed(true),
    );
    return () => {
      current = false;
    };
  }, []);

  useEffect(() => {
    if (focusId === null) return;
    nameButtons.current.get(focusId)?.focus();
    setFocusId(null);
  }, [focusId, list]);

  function setBusy(id: number, busy: boolean) {
    setPending((prev) => {
      const next = new Set(prev);
      if (busy) next.add(id);
      else next.delete(id);
      return next;
    });
  }

  function replace(updated: Ingredient) {
    setList((prev) => prev && prev.map((i) => (i.id === updated.id ? updated : i)));
  }

  async function togglePantry(item: Ingredient, pantry: boolean) {
    setActionError(null);
    setBusy(item.id, true);
    try {
      replace(await updateIngredient(item.id, { pantry }));
    } catch (e) {
      setActionError(messageOf(e));
    } finally {
      setBusy(item.id, false);
    }
  }

  async function remove(item: Ingredient) {
    setActionError(null);
    setBusy(item.id, true);
    try {
      await deleteIngredient(item.id);
      setList((prev) => prev && prev.filter((i) => i.id !== item.id));
      title.current?.focus();
    } catch (e) {
      setActionError(messageOf(e));
      // A recipe may use it now: show the fresh counts.
      if (e instanceof ApiError && e.status === 409) await reload();
    } finally {
      setBusy(item.id, false);
    }
  }

  function closeRename(id: number) {
    setRenamingId(null);
    setFocusId(id);
  }

  /** Resolves to an error message to show, or null once renamed. */
  async function rename(item: Ingredient, name: string): Promise<string | null> {
    try {
      replace(await updateIngredient(item.id, { name }));
    } catch (e) {
      return messageOf(e);
    }
    closeRename(item.id);
    // The new name may move the ingredient: the server gives the order.
    await reload();
    return null;
  }

  const shown = list && search(list, query);

  return (
    <div className={styles.screen}>
      <h1 ref={title} tabIndex={-1} className={styles.title}>
        Ingrédients
      </h1>
      <SearchField
        className={styles.search}
        label="Rechercher un ingrédient"
        value={query}
        onChange={setQuery}
      />

      <div className={styles.content}>
        {actionError && <ErrorBanner>{actionError}</ErrorBanner>}
        {loadFailed && (
          <div className={styles.message}>
            <ErrorBanner>{loadErrorMessage}</ErrorBanner>
            <Button variant="secondary" size="md" onClick={reload}>
              Réessayer
            </Button>
          </div>
        )}
        {list && list.length === 0 && (
          <p className={styles.message}>
            Aucun ingrédient pour l’instant. Ils se créent depuis le formulaire d’une recette.
          </p>
        )}
        {list && list.length > 0 && shown?.length === 0 && (
          <p className={styles.message}>Aucun ingrédient ne correspond à « {query.trim()} ».</p>
        )}

        {shown &&
          sections(shown).map((section) => (
            <section key={section.letter} aria-labelledby={`letter-${section.letter}`}>
              <h2 id={`letter-${section.letter}`} className={styles.letter}>
                {section.letter}
              </h2>
              <ul className={styles.list}>
                {section.items.map((item) =>
                  item.id === renamingId ? (
                    <RenameRow
                      key={item.id}
                      item={item}
                      onCancel={() => closeRename(item.id)}
                      onSubmit={(name) => rename(item, name)}
                    />
                  ) : (
                    <li key={item.id} className={styles.row}>
                      <button
                        type="button"
                        ref={(el) => {
                          if (el) nameButtons.current.set(item.id, el);
                          else nameButtons.current.delete(item.id);
                        }}
                        className={styles.name}
                        aria-label={`Renommer ${item.name}`}
                        onClick={() => setRenamingId(item.id)}
                      >
                        <span className={styles.nameText}>{item.name}</span>
                        <span className={styles.usage}>{usageLabel(item.usedBy)}</span>
                      </button>
                      {item.usedBy > 0 ? (
                        <Switch
                          label="Placard"
                          aria-label={`Placard : ${item.name}`}
                          checked={item.pantry}
                          disabled={pending.has(item.id)}
                          onChange={(pantry) => togglePantry(item, pantry)}
                        />
                      ) : (
                        <button
                          type="button"
                          className={styles.delete}
                          aria-label={`Supprimer ${item.name}`}
                          disabled={pending.has(item.id)}
                          onClick={() => remove(item)}
                        >
                          Supprimer
                        </button>
                      )}
                    </li>
                  ),
                )}
              </ul>
            </section>
          ))}

        <button type="button" className={styles.logout} onClick={onSignOut}>
          Se déconnecter
        </button>
      </div>
    </div>
  );
}

interface RenameRowProps {
  item: Ingredient;
  onCancel: () => void;
  onSubmit: (name: string) => Promise<string | null>;
}

/** A row in renaming: the field, ✓ to save (or Entrée), × to cancel (or Échap). */
function RenameRow({ item, onCancel, onSubmit }: RenameRowProps) {
  const [draft, setDraft] = useState(item.name);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const errorId = `rename-${item.id}-error`;

  async function submit(e: FormEvent) {
    e.preventDefault();
    if (busy) return;
    if (draft === item.name) {
      onCancel();
      return;
    }
    setBusy(true);
    const message = await onSubmit(draft);
    // On success the row is gone; only an error keeps it.
    if (message !== null) {
      setError(message);
      setBusy(false);
    }
  }

  function onKeyDown(e: KeyboardEvent<HTMLInputElement>) {
    if (e.key === "Escape") {
      e.preventDefault();
      onCancel();
    }
  }

  return (
    <li className={styles.renameRow}>
      <form className={styles.renameForm} onSubmit={submit}>
        <label htmlFor={`rename-${item.id}`} className="visually-hidden">
          Nouveau nom
        </label>
        <input
          id={`rename-${item.id}`}
          className={styles.renameInput}
          value={draft}
          maxLength={60}
          autoFocus
          autoComplete="off"
          enterKeyHint="done"
          aria-invalid={error ? true : undefined}
          aria-describedby={error ? errorId : undefined}
          onChange={(e) => {
            setDraft(e.target.value);
            setError(null);
          }}
          onKeyDown={onKeyDown}
        />
        <button
          type="submit"
          className={styles.confirm}
          aria-label="Valider le nouveau nom"
          disabled={busy}
        >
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
            <path d="M5 12.5l4.5 4.5L19 7.5" />
          </svg>
        </button>
        <button type="button" className={styles.cancel} aria-label="Annuler" onClick={onCancel}>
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
            <path d="M6 6l12 12M18 6L6 18" />
          </svg>
        </button>
      </form>
      {error && <ErrorBanner id={errorId}>{error}</ErrorBanner>}
    </li>
  );
}
