import type { MouseEvent } from "react";
import { followLink } from "../router";
import type { RecipeSummary } from "../types";
import { RecipeImage } from "./RecipeImage";
import styles from "./RecipeCard.module.css";

/**
 * A card of the recipe grid (DESIGN §2): the image and the title, which links to the
 * recipe; the whole card can be tapped. The + / ✓ selection button comes in T12.
 */
export function RecipeCard({ recipe }: { recipe: RecipeSummary }) {
  const href = `/recipes/${recipe.id}`;
  return (
    <article className={styles.card}>
      <div className={styles.media}>
        <RecipeImage title={recipe.title} photoId={recipe.photoId} size="card" />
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
