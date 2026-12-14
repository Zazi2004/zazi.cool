import type { ButtonHTMLAttributes, ReactNode } from "react";
import styles from "./Button.module.css";

export type ButtonVariant = "primary" | "secondary" | "highlight" | "danger";

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: ButtonVariant;
  /** An icon shown before the label (decorative: give it aria-hidden). */
  icon?: ReactNode;
  /** The hard offset shadow of an isolated main button (DESIGN §1). */
  shadow?: boolean;
  /** "lg" = 56 px (default), "md" = 48 px. */
  size?: "lg" | "md";
  fullWidth?: boolean;
}

/** Text button of DESIGN §2. A button is type="button" unless said otherwise. */
export function Button({
  variant = "primary",
  icon,
  shadow = false,
  size = "lg",
  fullWidth = false,
  type = "button",
  className,
  children,
  ...rest
}: ButtonProps) {
  const classes = [
    styles.button,
    styles[variant],
    size === "md" && styles.md,
    shadow && styles.shadow,
    fullWidth && styles.full,
    className,
  ]
    .filter(Boolean)
    .join(" ");
  return (
    <button type={type} className={classes} {...rest}>
      {icon}
      {children}
    </button>
  );
}
