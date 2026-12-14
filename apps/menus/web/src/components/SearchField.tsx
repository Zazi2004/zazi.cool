import { useId, useRef, type InputHTMLAttributes } from "react";
import styles from "./SearchField.module.css";

interface SearchFieldProps extends Omit<
  InputHTMLAttributes<HTMLInputElement>,
  "id" | "type" | "value" | "onChange"
> {
  /** Accessible name of the field (visually hidden), also used as placeholder. */
  label: string;
  value: string;
  onChange: (value: string) => void;
}

/**
 * Search field of DESIGN §2: a magnifier, the input and, when there is text, an
 * « Effacer la recherche » button that empties it and gives the focus back.
 */
export function SearchField({ label, value, onChange, className, ...rest }: SearchFieldProps) {
  const id = useId();
  const input = useRef<HTMLInputElement>(null);
  return (
    <div className={[styles.field, className].filter(Boolean).join(" ")}>
      <label htmlFor={id} className="visually-hidden">
        {label}
      </label>
      <svg
        className={styles.icon}
        width="20"
        height="20"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="2.2"
        strokeLinecap="square"
        strokeLinejoin="miter"
        aria-hidden="true"
      >
        <circle cx="11" cy="11" r="7" />
        <path d="M20 20l-4-4" />
      </svg>
      <input
        ref={input}
        id={id}
        type="search"
        className={styles.input}
        placeholder={label}
        autoComplete="off"
        value={value}
        onChange={(e) => onChange(e.target.value)}
        {...rest}
      />
      {value !== "" && (
        <button
          type="button"
          className={styles.clear}
          aria-label="Effacer la recherche"
          onClick={() => {
            onChange("");
            input.current?.focus();
          }}
        >
          <svg
            width="18"
            height="18"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="2.6"
            strokeLinecap="square"
            strokeLinejoin="miter"
            aria-hidden="true"
          >
            <path d="M6 6l12 12M18 6L6 18" />
          </svg>
        </button>
      )}
    </div>
  );
}
