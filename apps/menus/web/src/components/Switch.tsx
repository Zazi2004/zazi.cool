import type { InputHTMLAttributes } from "react";
import styles from "./Switch.module.css";

interface SwitchProps extends Omit<
  InputHTMLAttributes<HTMLInputElement>,
  "type" | "role" | "onChange" | "checked"
> {
  /** Visible label, before the switch (« Placard »). */
  label: string;
  checked: boolean;
  onChange: (checked: boolean) => void;
}

/**
 * On/off switch of DESIGN §2: a real checkbox with role="switch", visually hidden; the
 * state reads from the position of the square, never from the color alone. Give an
 * aria-label that starts with the visible label when the label alone is ambiguous
 * (« Placard : Cumin »).
 */
export function Switch({ label, checked, onChange, className, ...rest }: SwitchProps) {
  return (
    <label className={[styles.switch, className].filter(Boolean).join(" ")}>
      <span>{label}</span>
      <input
        type="checkbox"
        role="switch"
        className={styles.input}
        checked={checked}
        onChange={(e) => onChange(e.target.checked)}
        {...rest}
      />
      <span className={styles.track} aria-hidden="true">
        <span className={styles.thumb} />
      </span>
    </label>
  );
}
