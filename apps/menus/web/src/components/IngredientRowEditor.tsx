import { quantityLabel } from "../lib/quantity";
import type { FormLine } from "../lib/recipeForm";
import { IconButton } from "./IconButton";
import styles from "./IngredientRowEditor.module.css";

interface IngredientRowEditorProps {
  line: FormLine;
  /** 1-based, for the labels (« Monter la ligne 2 »). */
  number: number;
  isFirst: boolean;
  isLast: boolean;
  onEdit: () => void;
  onMove: (delta: -1 | 1) => void;
}

export function ArrowIcon({ up }: { up: boolean }) {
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
      <path d={up ? "M6 14l6-6 6 6" : "M6 10l6 6 6-6"} />
    </svg>
  );
}

/**
 * Compact row of an ingredient in the form (DESIGN §5): the whole row is a button that
 * opens its sheet, followed by ↑ and ↓ (disabled at the ends, never hidden).
 */
export function IngredientRowEditor({
  line,
  number,
  isFirst,
  isLast,
  onEdit,
  onMove,
}: IngredientRowEditorProps) {
  const quantity = quantityLabel(line.quantity, line.unit);
  return (
    <li className={styles.row}>
      <button
        type="button"
        className={styles.edit}
        aria-label={`Modifier la ligne ${number} : ${[quantity, line.name].filter(Boolean).join(" ")}`}
        onClick={onEdit}
      >
        <span className={styles.quantity}>{quantity || "—"}</span>
        <span className={styles.name}>
          {line.name}
          {line.note && <span className={styles.note}>{line.note}</span>}
        </span>
      </button>
      <div className={styles.moves}>
        <IconButton
          label={`Monter la ligne ${number}`}
          icon={<ArrowIcon up />}
          disabled={isFirst}
          onClick={() => onMove(-1)}
        />
        <IconButton
          label={`Descendre la ligne ${number}`}
          icon={<ArrowIcon up={false} />}
          disabled={isLast}
          onClick={() => onMove(1)}
        />
      </div>
    </li>
  );
}
