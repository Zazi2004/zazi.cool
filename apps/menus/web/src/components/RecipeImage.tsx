import { useLayoutEffect, useRef } from "react";
import { APLAT_TEXT, aplatColor, initialOf } from "../lib/aplatColor";
import styles from "./RecipeImage.module.css";

interface RecipeImageProps {
  title: string;
  /** The photo of the recipe; shown from T10, the flat color stands in until then. */
  photoId: number | null;
  className?: string;
}

/**
 * The 4:3 image of a recipe (DESIGN §2): its photo or, without one, a flat color drawn
 * from the title with the initial in white.
 */
export function RecipeImage({ title, className }: RecipeImageProps) {
  const aplat = useRef<HTMLDivElement>(null);

  // The CSP refuses style attributes: the color goes through the CSSOM, which it allows.
  useLayoutEffect(() => {
    const style = aplat.current?.style;
    style?.setProperty("--aplat", aplatColor(title));
    style?.setProperty("--aplat-text", APLAT_TEXT);
  }, [title]);

  return (
    <div
      ref={aplat}
      role="img"
      aria-label={`${title}, sans photo`}
      className={[styles.aplat, className].filter(Boolean).join(" ")}
    >
      <span aria-hidden="true">{initialOf(title)}</span>
    </div>
  );
}
