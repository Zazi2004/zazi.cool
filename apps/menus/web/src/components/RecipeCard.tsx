import type { MouseEvent } from "react";
import { followLink } from "../router";
import type { RecipeSummary } from "../types";
import { RecipeImage } from "./RecipeImage";
import styles from "./RecipeCard.module.css";

interface RecipeCardProps {
  recipe: RecipeSummary;
  /** Whether the recipe is in the shopping selection. */
  selected: boolean;
  onToggle: () => void;
}

function ToggleIcon({ selected }: { selected: boolean }) {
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
      <path d={selected ? "M5 12.5l4.5 4.5L19 7.5" : "M12 5v14M5 12h14"} />
    </svg>
  );
}

/**
 * A card of the recipe grid (DESIGN §2): the image and the title, which links to the
 * recipe; the whole card can be tapped. The + / ✓ button at the top right adds the
 * recipe to the shopping selection or removes it; it sits above the link.
 */
export function RecipeCard({ recipe, selected, onToggle }: RecipeCardProps) {
  const href = `/recipes/${recipe.id}`;
  return (
    <article className={styles.card}>
      <div className={styles.media}>
        <RecipeImage title={recipe.title} photoId={recipe.photoId} size="card" />
        <button
          type="button"
          className={styles.toggle}
          aria-pressed={selected}
          aria-label={
            selected
              ? `Retirer « ${recipe.title} » de la liste de courses`
              : `Ajouter « ${recipe.title} » à la liste de courses`
          }
          onClick={onToggle}
        >
          <ToggleIcon selected={selected} />
        </button>
      </div>
      <h2 className={styles.title}>
        <a
          href={href}
          className={styles.link}
          onClick={(e: MouseEvent<HTMLAnchorElement>) => followLink(e, href)}
        >
          {recipe.title}
        </a>
      </h2>
    </article>
  );
}
