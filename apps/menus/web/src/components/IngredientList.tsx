import type { RecipeLine } from "../types";
import styles from "./IngredientList.module.css";

function Lines({ lines }: { lines: readonly RecipeLine[] }) {
  return (
    <ul className={styles.list}>
      {lines.map((line, i) => (
        <li key={`${line.ingredientId}-${i}`} className={styles.line}>
          {/* The quantity comes formatted by the server (NF2): shown as is. */}
          <span className={styles.quantity}>{line.display}</span>
          <span className={styles.name}>
            {line.name}
            {line.note && <span className={styles.note}>, {line.note}</span>}
          </span>
        </li>
      ))}
    </ul>
  );
}

/**
 * The ingredients of a recipe page (DESIGN §2): quantity in red, name, note in grey;
 * the pantry ones grouped under « Épices et placard ».
 */
export function IngredientList({ lines }: { lines: readonly RecipeLine[] }) {
  const toBuy = lines.filter((l) => !l.pantry);
  const pantry = lines.filter((l) => l.pantry);
  return (
    <>
      {toBuy.length > 0 && <Lines lines={toBuy} />}
      {pantry.length > 0 && (
        <>
          <h3 className={styles.pantryTitle}>Épices et placard</h3>
          <Lines lines={pantry} />
        </>
      )}
    </>
  );
}
