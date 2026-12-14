import { useId } from "react";
import styles from "./CheckRow.module.css";

interface CheckRowProps {
  /** The name of the item (« Riz »). */
  label: string;
  /** Quantity shown after a dash, as sent by the server (« 300 g »); "" for none. */
  detail: string;
  checked: boolean;
  onChange: (checked: boolean) => void;
}

/**
 * A line of the shopping list (DESIGN §2): the whole line is the label of a real
 * checkbox, hidden visually; the square drawn next to the name shows its state.
 */
export function CheckRow({ label, detail, checked, onChange }: CheckRowProps) {
  const id = useId();
  return (
    <label htmlFor={id} className={styles.row}>
      <input
        id={id}
        type="checkbox"
        className={`visually-hidden ${styles.input}`}
        checked={checked}
        onChange={(e) => onChange(e.target.checked)}
      />
      <span className={styles.box} aria-hidden="true">
        {checked && (
          <svg
            width="18"
            height="18"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="3"
            strokeLinecap="square"
            strokeLinejoin="miter"
          >
            <path d="M5 12.5l4.5 4.5L19 7.5" />
          </svg>
        )}
      </span>
      <span className={styles.text}>
        {label}
        {detail && (
          <>
            {" — "}
            <span className={styles.detail}>{detail}</span>
          </>
        )}
      </span>
    </label>
  );
}
