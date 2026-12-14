import { useEffect, useRef, useState } from "react";
import { ApiError, deleteRecipe, getRecipe, selectRecipe, unselectRecipe } from "../api";
import { Button } from "../components/Button";
import { ErrorBanner } from "../components/ErrorBanner";
import { IconButton } from "../components/IconButton";
import { IngredientList } from "../components/IngredientList";
import { MacrosBlock } from "../components/MacrosBlock";
import { hasMacros } from "../lib/macros";
import { RecipeImage } from "../components/RecipeImage";
import { Sheet } from "../components/Sheet";
import { Stepper } from "../components/Stepper";
import { TagList } from "../components/Tag";
import { latest } from "../lib/latest";
import {
  selectedServings,
  selection,
  selectionButton,
  useSelection,
  withoutRecipe,
  withRecipe,
} from "../lib/selection";
import { followLink, navigate } from "../router";
import type { Recipe } from "../types";
import styles from "./RecipeScreen.module.css";

const MIN_SERVINGS = 1;
const MAX_SERVINGS = 50;
const loadErrorMessage = "Impossible de charger la recette.";
const scaleErrorMessage = "Impossible de recalculer les quantités. Réessaie.";
const deleteErrorMessage = "Impossible de supprimer la recette. Réessaie.";

type Load =
  | { state: "loading" }
  | { state: "missing" }
  | { state: "failed" }
  | { state: "ok"; recipe: Recipe };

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

const backPath = "M15 5l-7 7 7 7";
const editPath = "M4 20h4L19 9l-4-4L4 16z";
const trashPath = "M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13";
const plusPath = "M12 5v14M5 12h14";
const checkPath = "M5 12.5l4.5 4.5L19 7.5";

/**
 * A recipe page (spec §5 « Fiche recette », DESIGN §4 « Fiche recette » and « Bureau »).
 * The Stepper asks the server for the quantities of each number of servings (NF2) and
 * applies only the answer of the last request; the stored recipe never changes. The
 * selection button adds the recipe to the shopping list at the servings shown, removes
 * it, or saves new servings (three states, `selectionButton`).
 */
export function RecipeScreen({ id }: { id: number }) {
  const [load, setLoad] = useState<Load>({ state: "loading" });
  // The Stepper follows the taps at once; the lines follow the server's answers.
  const [servings, setServings] = useState(0);
  const [scaleError, setScaleError] = useState(false);
  const [confirming, setConfirming] = useState(false);
  const [deleting, setDeleting] = useState(false);
  const [deleteError, setDeleteError] = useState<string | null>(null);
  const requests = useRef(latest());
  // The servings the shown lines are for: where the Stepper goes back after a failure.
  const shownServings = useRef(0);
  const { list: shopping, error: selectionError } = useSelection();

  function show(recipe: Recipe) {
    shownServings.current = recipe.shownServings;
    setLoad({ state: "ok", recipe });
  }

  useEffect(() => {
    let current = true;
    setLoad({ state: "loading" });
    getRecipe(id).then(
      (recipe) => {
        if (!current) return;
        show(recipe);
        setServings(recipe.shownServings);
      },
      (err: unknown) => {
        if (!current) return;
        setLoad({ state: err instanceof ApiError && err.status === 404 ? "missing" : "failed" });
      },
    );
    return () => {
      current = false;
    };
  }, [id]);

  async function changeServings(next: number) {
    setServings(next);
    setScaleError(false);
    const ticket = requests.current.start();
    try {
      const recipe = await getRecipe(id, next);
      if (requests.current.isLatest(ticket)) show(recipe);
    } catch {
      if (!requests.current.isLatest(ticket)) return;
      // Back to the number the lines are shown for, so the two never disagree.
      setServings(shownServings.current);
      setScaleError(true);
    }
  }

  function leaveDeleted() {
    // The server removed the recipe from the selection too (CA3): the badge must follow.
    void selection.refresh();
    navigate("/");
  }

  async function confirmDelete() {
    setDeleting(true);
    setDeleteError(null);
    try {
      await deleteRecipe(id);
      leaveDeleted();
    } catch (err) {
      // Already gone (deleted from another device): the result is the one wanted.
      if (err instanceof ApiError && err.status === 404) {
        leaveDeleted();
        return;
      }
      setDeleteError(
        err instanceof ApiError && err.status !== 0 ? err.message : deleteErrorMessage,
      );
      setDeleting(false);
    }
  }

  if (load.state === "loading") return <div className={styles.screen} aria-busy="true" />;
  if (load.state === "missing" || load.state === "failed") {
    return (
      <div className={[styles.screen, styles.message].join(" ")}>
        <h1 className={styles.messageTitle}>
          {load.state === "missing" ? "Recette introuvable" : "Recette"}
        </h1>
        {load.state === "missing" ? (
          <p className={styles.muted}>Cette recette n'existe pas ou a été supprimée.</p>
        ) : (
          <ErrorBanner>{loadErrorMessage}</ErrorBanner>
        )}
        <a href="/" className={styles.textLink} onClick={(e) => followLink(e, "/")}>
          Retour aux recettes
        </a>
      </div>
    );
  }

  const { recipe } = load;
  const edit = () => navigate(`/recipes/${recipe.id}/edit`);
  const button = selectionButton(selectedServings(shopping, recipe.id), servings);
  function toggleSelection() {
    if (button.action === "remove") {
      void selection.write(() => unselectRecipe(recipe.id), {
        optimistic: (l) => withoutRecipe(l, recipe.id),
      });
      return;
    }
    const entry = { recipeId: recipe.id, title: recipe.title, servings };
    void selection.write(() => selectRecipe(recipe.id, entry.servings), {
      optimistic: (l) => withRecipe(l, entry),
    });
  }
  const askDelete = () => {
    setDeleteError(null);
    setConfirming(true);
  };

  return (
    <div className={styles.screen}>
      <a href="/" className={styles.backText} onClick={(e) => followLink(e, "/")}>
        <Icon d={backPath} />
        Recettes
      </a>

      <div className={styles.layout}>
        <div className={styles.media}>
          <RecipeImage
            className={styles.image}
            title={recipe.title}
            photoId={recipe.photoId}
            size="full"
          />
          <a
            href="/"
            className={styles.backIcon}
            aria-label="Retour aux recettes"
            onClick={(e) => followLink(e, "/")}
          >
            <Icon d={backPath} size={22} />
          </a>
          <div className={styles.imageActions}>
            <IconButton
              variant="onImage"
              label="Modifier la recette"
              icon={<Icon d={editPath} />}
              onClick={edit}
            />
            <IconButton
              variant="onImage"
              label="Supprimer la recette"
              icon={<Icon d={trashPath} />}
              onClick={askDelete}
            />
          </div>
        </div>

        <div className={styles.content}>
          <h1 className={styles.title}>{recipe.title}</h1>
          <TagList tags={recipe.tags} />

          {/* On a phone, the selection button is fixed above the TabBar. */}
          <div className={styles.servings}>
            <Stepper
              label="Portions"
              unitLabel="portion"
              value={servings}
              min={MIN_SERVINGS}
              max={MAX_SERVINGS}
              onChange={changeServings}
            />
            <div className={styles.selectBar}>
              <Button
                className={styles.selectButton}
                variant={button.variant}
                aria-pressed={button.pressed}
                icon={button.action === "add" ? <Icon d={plusPath} /> : undefined}
                fullWidth
                onClick={toggleSelection}
              >
                {button.label}
                {button.check && <Icon d={checkPath} />}
              </Button>
            </div>
          </div>
          {scaleError && <ErrorBanner>{scaleErrorMessage}</ErrorBanner>}
          {selectionError && <ErrorBanner>{selectionError}</ErrorBanner>}

          {recipe.ingredients.length > 0 && (
            <section className={styles.section} aria-labelledby="ingredients-title">
              <h2 id="ingredients-title" className={styles.sectionTitle}>
                Ingrédients
              </h2>
              <IngredientList lines={recipe.ingredients} />
            </section>
          )}

          {recipe.steps.length > 0 && (
            <section className={styles.section} aria-labelledby="steps-title">
              <h2 id="steps-title" className={styles.sectionTitle}>
                Étapes
              </h2>
              <ol className={styles.steps}>
                {recipe.steps.map((step, i) => (
                  <li key={i} className={styles.step}>
                    <span className={styles.stepNumber} aria-hidden="true">
                      {i + 1}
                    </span>
                    <p className={styles.stepText}>
                      <span className="visually-hidden">Étape {i + 1} : </span>
                      {step}
                    </p>
                  </li>
                ))}
              </ol>
            </section>
          )}

          {hasMacros(recipe.macros) && (
            <section className={styles.section} aria-labelledby="macros-title">
              <h2 id="macros-title" className={styles.sectionTitle}>
                Macros par portion
              </h2>
              <MacrosBlock macros={recipe.macros} />
            </section>
          )}
        </div>

        <div className={styles.actions}>
          <Button variant="secondary" size="md" icon={<Icon d={editPath} />} onClick={edit}>
            Modifier
          </Button>
          <Button variant="secondary" size="md" icon={<Icon d={trashPath} />} onClick={askDelete}>
            Supprimer
          </Button>
        </div>
      </div>

      <Sheet
        open={confirming}
        onClose={() => setConfirming(false)}
        title={`Supprimer « ${recipe.title} » ?`}
      >
        <p className={styles.muted}>Cette action est définitive.</p>
        {deleteError && <ErrorBanner>{deleteError}</ErrorBanner>}
        <Button icon={<Icon d={trashPath} />} fullWidth disabled={deleting} onClick={confirmDelete}>
          Supprimer
        </Button>
        <Button
          variant="secondary"
          fullWidth
          data-autofocus
          disabled={deleting}
          onClick={() => setConfirming(false)}
        >
          Annuler
        </Button>
      </Sheet>
    </div>
  );
}
