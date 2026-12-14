import type { ButtonHTMLAttributes, ReactNode } from "react";
import styles from "./IconButton.module.css";

export type IconButtonVariant = "outline" | "solid" | "onImage" | "plain";

interface IconButtonProps extends Omit<ButtonHTMLAttributes<HTMLButtonElement>, "aria-label"> {
  /** The icon (decorative: give it aria-hidden). */
  icon: ReactNode;
  /** Required: an icon alone says nothing to a screen reader (DESIGN §3). */
  label: string;
  variant?: IconButtonVariant;
}

/** 44 × 44 px icon button of DESIGN §2; the label becomes its aria-label. */
export function IconButton({
  icon,
  label,
  variant = "plain",
  type = "button",
  className,
  ...rest
}: IconButtonProps) {
  const classes = [styles.iconButton, styles[variant], className].filter(Boolean).join(" ");
  return (
    <button type={type} aria-label={label} className={classes} {...rest}>
      {icon}
    </button>
  );
}
