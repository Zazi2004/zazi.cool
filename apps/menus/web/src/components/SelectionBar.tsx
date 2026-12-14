import { recipesLabel } from "../lib/selection";
import { followLink } from "../router";
import styles from "./SelectionBar.module.css";

/**
 * « N recettes · Liste de courses → » (DESIGN §2): a link to Courses, fixed above the
 * TabBar on a phone and at the bottom of the grid on a computer. The caller shows it
 * only while the selection is not empty.
 */
export function SelectionBar({ count }: { count: number }) {
  return (
    <a href="/shopping" className={styles.bar} onClick={(e) => followLink(e, "/shopping")}>
      <span>{recipesLabel(count)}</span>
      <span className={styles.go}>
        Liste de courses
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
          <path d="M5 12h14M13 6l6 6-6 6" />
        </svg>
      </span>
    </a>
  );
}
