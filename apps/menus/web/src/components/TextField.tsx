import { useId, type InputHTMLAttributes, type Ref } from "react";
import { ErrorBanner } from "./ErrorBanner";
import styles from "./TextField.module.css";

interface TextFieldProps extends Omit<InputHTMLAttributes<HTMLInputElement>, "id"> {
  label: string;
  /** Shown in an ErrorBanner under the field, which is then marked invalid. */
  error?: string | null;
  hint?: string;
  /** The <input> (React 19 passes ref as a prop). */
  ref?: Ref<HTMLInputElement>;
}

/** Labelled text field of DESIGN §2, with its hint and error wired for screen readers. */
export function TextField({ label, error, hint, className, ...rest }: TextFieldProps) {
  const id = useId();
  const hintId = `${id}-hint`;
  const errorId = `${id}-error`;
  const describedBy = [hint && hintId, error && errorId].filter(Boolean).join(" ") || undefined;
  return (
    <div className={[styles.field, className].filter(Boolean).join(" ")}>
      <label htmlFor={id} className={styles.label}>
        {label}
      </label>
      <input
        id={id}
        className={styles.input}
        aria-invalid={error ? true : undefined}
        aria-describedby={describedBy}
        {...rest}
      />
      {hint && (
        <p id={hintId} className={styles.hint}>
          {hint}
        </p>
      )}
      {error && <ErrorBanner id={errorId}>{error}</ErrorBanner>}
    </div>
  );
}
