import type { ButtonHTMLAttributes } from "react";
import styles from "./Chip.module.css";

interface ChipProps extends Omit<
  ButtonHTMLAttributes<HTMLButtonElement>,
  "aria-pressed" | "onClick" | "onToggle" | "children"
> {
  label: string;
  pressed: boolean;
  onToggle: (pressed: boolean) => void;
}

/**
 * Filter chip of DESIGN §2: a toggle button (aria-pressed), yellow when active. The
 * removable chip of the recipe form (T8) extends this component.
 */
export function Chip({ label, pressed, onToggle, type = "button", className, ...rest }: ChipProps) {
  return (
    <button
      type={type}
      aria-pressed={pressed}
      className={[styles.chip, className].filter(Boolean).join(" ")}
      onClick={() => onToggle(!pressed)}
      {...rest}
    >
      {label}
    </button>
  );
}
