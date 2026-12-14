import { useEffect, useRef, useState } from "react";
import { listRecipes, selectRecipe, unselectRecipe } from "../api";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { ErrorBanner } from "../components/ErrorBanner";
import { IconButton } from "../components/IconButton";
import { RecipeCard } from "../components/RecipeCard";
import { SearchField } from "../components/SearchField";
import { SelectionBar } from "../components/SelectionBar";
import { allTags, filterRecipes, noResultText } from "../lib/filter";
import {
  selectedServings,
  selection,
  useSelection,
  withoutRecipe,
  withRecipe,
} from "../lib/selection";
import { navigate } from "../router";
import type { RecipeSummary } from "../types";
import styles from "./RecipesScreen.module.css";

const loadErrorMessage = "Impossible de charger les recettes.";

function newRecipe() {
  navigate("/recipes/new");
}

function PlusIcon({ size }: { size: number }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="3"
      strokeLinecap="square"
      strokeLinejoin="miter"
      aria-hidden="true"
    >
      <path d="M12 5v14M5 12h14" />
    </svg>
  );
}

/**
 * The « Recettes » tab (spec §5, DESIGN §4 « Recettes » and « Bureau »): the grid of
 * every recipe, filtered on the front by the search (title without case nor accents)
 * and the tag chips (all selected tags, AND). The + / ✓ of a card adds the recipe to
 * the shopping selection at its own servings, or removes it.
 */
export function RecipesScreen() {
  const [list, setList] = useState<RecipeSummary[] | null>(null);
  const [loadFailed, setLoadFailed] = useState(false);
  const [query, setQuery] = useState("");
  const [selected, setSelected] = useState<readonly string[]>([]);
  const title = useRef<HTMLHeadingElement>(null);
  const { list: shopping, error: selectionError } = useSelection();

  async function load() {
    setLoadFailed(false);
    try {
      setList(await listRecipes());
    } catch {
      setLoadFailed(true);
    }
  }

  useEffect(() => {
    let current = true;
    listRecipes().then(
      (items) => current && setList(items),
      () => current && setLoadFailed(true),
    );
    return () => {
      current = false;
    };
  }, []);

  function toggleTag(tag: string, pressed: boolean) {
    setSelected((prev) => (pressed ? [...prev, tag] : prev.filter((t) => t !== tag)));
  }

  function toggleSelected(recipe: RecipeSummary) {
    if (selectedServings(shopping, recipe.id) === undefined) {
      const entry = { recipeId: recipe.id, title: recipe.title, servings: recipe.servings };
      void selection.write(() => selectRecipe(recipe.id), {
        optimistic: (l) => withRecipe(l, entry),
      });
    } else {
      void selection.write(() => unselectRecipe(recipe.id), {
        optimistic: (l) => withoutRecipe(l, recipe.id),
      });
    }
  }

  function clearAll() {
    setQuery("");
    setSelected([]);
    // The button disappears with the state it belongs to: keep the focus on the screen.
    title.current?.focus();
  }

  const empty = list !== null && list.length === 0;
  const tags = list ? allTags(list) : [];
  // The chips in the order of the list, whatever the order they were pressed in.
  const active = tags.filter((t) => selected.includes(t));
  const shown = list && filterRecipes(list, query, active);
  const selectedCount = shopping?.recipes.length ?? 0;
  const noResult = shown !== null && !empty && shown.length === 0 && noResultText(query, active);

  return (
    <div className={[styles.screen, selectedCount > 0 && styles.withBar].filter(Boolean).join(" ")}>
      <div className={styles.head}>
        <h1 ref={title} tabIndex={-1} className={styles.title}>
          Recettes
        </h1>
        {!empty && (
          <SearchField
            className={styles.search}
            label="Rechercher une recette"
            value={query}
            onChange={setQuery}
          />
        )}
        <IconButton
          className={styles.plus}
          variant="solid"
          label="Nouvelle recette"
          icon={<PlusIcon size={26} />}
          onClick={newRecipe}
        />
        <Button
          className={styles.newButton}
          size="md"
          shadow
          icon={<PlusIcon size={20} />}
          onClick={newRecipe}
        >
          Nouvelle recette
        </Button>
      </div>

      {tags.length > 0 && (
        <div role="group" aria-label="Filtrer par étiquette" className={styles.chips}>
          {tags.map((tag) => (
            <Chip
              key={tag}
              label={tag}
              pressed={active.includes(tag)}
              onToggle={(pressed) => toggleTag(tag, pressed)}
            />
          ))}
        </div>
      )}

      {selectionError && (
        <div className={styles.loadError}>
          <ErrorBanner>{selectionError}</ErrorBanner>
        </div>
      )}

      {loadFailed && (
        <div className={styles.loadError}>
          <ErrorBanner>{loadErrorMessage}</ErrorBanner>
          <Button variant="secondary" size="md" onClick={load}>
            Réessayer
          </Button>
        </div>
      )}

      {empty && (
        <div className={styles.empty}>
          <div aria-hidden="true" className={styles.emptyCards}>
            <div />
            <div />
          </div>
          <h2 className={styles.emptyTitle}>Aucune recette pour l’instant</h2>
          <p className={styles.text}>
            Ajoute ta première recette : une photo, les ingrédients, les étapes. Tu pourras ensuite
            en faire une liste de courses.
          </p>
          <Button
            className={styles.emptyButton}
            shadow
            fullWidth
            icon={<PlusIcon size={22} />}
            onClick={newRecipe}
          >
            Créer ma première recette
          </Button>
        </div>
      )}

      {noResult && (
        <div className={styles.noResult}>
          <svg
            width="40"
            height="40"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="2.4"
            strokeLinecap="square"
            strokeLinejoin="miter"
            aria-hidden="true"
          >
            <circle cx="11" cy="11" r="7" />
            <path d="M20 20l-4-4" />
          </svg>
          <h2 className={styles.noResultTitle}>{noResult.title}</h2>
          <p className={styles.text}>{noResult.detail}</p>
          <Button variant="secondary" size="md" onClick={clearAll}>
            Tout effacer
          </Button>
        </div>
      )}

      {shown && shown.length > 0 && (
        <ul className={styles.grid}>
          {shown.map((recipe) => (
            <li key={recipe.id}>
              <RecipeCard
                recipe={recipe}
                selected={selectedServings(shopping, recipe.id) !== undefined}
                onToggle={() => toggleSelected(recipe)}
              />
            </li>
          ))}
        </ul>
      )}

      {shown && !empty && (
        <p role="status" className="visually-hidden">
          {shown.length === list.length
            ? ""
            : `${shown.length} recette${shown.length > 1 ? "s" : ""} sur ${list.length}`}
        </p>
      )}

      {selectedCount > 0 && <SelectionBar count={selectedCount} />}
    </div>
  );
}
