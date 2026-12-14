import { useLayoutEffect, useRef, useState } from "react";
import { APLAT_TEXT, aplatColor, initialOf } from "../lib/aplatColor";
import styles from "./RecipeImage.module.css";

interface RecipeImageProps {
  title: string;
  photoId: number | null;
  /** "card" (480 px square, grid) or "full" (1 600 × 1 200, recipe page). */
  size: "card" | "full";
  className?: string;
}

/**
 * The 4:3 image of a recipe (DESIGN §2): its photo or, without one, a flat color drawn
 * from the title with the initial in white. The card size is the centre square of the
 * photo, shown here in 4:3 (its centre again); the full size is the framed area itself.
 */
export function RecipeImage({ title, photoId, size, className }: RecipeImageProps) {
  // A photo that fails to load (deleted meanwhile, network) falls back to the flat color.
  const [broken, setBroken] = useState<number | null>(null);
  const classes = (base: string | undefined) => [base, className].filter(Boolean).join(" ");

  if (photoId !== null && broken !== photoId) {
    return (
      <img
        className={classes(styles.photo)}
        src={`/api/photos/${photoId}?size=${size}`}
        alt={title}
        loading={size === "card" ? "lazy" : undefined}
        decoding="async"
        onError={() => setBroken(photoId)}
      />
    );
  }
  return <Aplat title={title} className={classes(styles.aplat)} />;
}

function Aplat({ title, className }: { title: string; className?: string }) {
  const aplat = useRef<HTMLDivElement>(null);

  // The CSP refuses style attributes: the color goes through the CSSOM, which it allows.
  useLayoutEffect(() => {
    const style = aplat.current?.style;
    style?.setProperty("--aplat", aplatColor(title));
    style?.setProperty("--aplat-text", APLAT_TEXT);
  }, [title]);

  return (
    <div ref={aplat} role="img" aria-label={`${title}, sans photo`} className={className}>
      <span aria-hidden="true">{initialOf(title)}</span>
    </div>
  );
}
