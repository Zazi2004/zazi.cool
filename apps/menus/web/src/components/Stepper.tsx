import styles from "./Stepper.module.css";

interface StepperProps {
  value: number;
  min: number;
  max: number;
  onChange: (value: number) => void;
  /** Visible label and name of the group (« Portions »). */
  label: string;
  /** Singular unit read after the value (« portion »); an « s » is added from 2. */
  unitLabel: string;
  /** Name of the group, when it says more than the label (« Portions, de 1 à 50 »). */
  groupLabel?: string;
  className?: string;
  labelClassName?: string;
}

function MinusIcon() {
  return (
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
      <path d="M5 12h14" />
    </svg>
  );
}

function PlusIcon() {
  return (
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
      <path d="M12 5v14M5 12h14" />
    </svg>
  );
}

/**
 * − value + (DESIGN §2): the buttons are disabled at the bounds, never hidden, and the
 * value is announced when it changes.
 */
export function Stepper({
  value,
  min,
  max,
  onChange,
  label,
  unitLabel,
  groupLabel,
  className,
  labelClassName,
}: StepperProps) {
  const unit = value >= 2 ? `${unitLabel}s` : unitLabel;
  return (
    <div className={[styles.row, className].filter(Boolean).join(" ")}>
      <span className={[styles.label, labelClassName].filter(Boolean).join(" ")} aria-hidden="true">
        {label}
      </span>
      <div role="group" aria-label={groupLabel ?? label} className={styles.stepper}>
        <button
          type="button"
          className={styles.button}
          aria-label={`Retirer une ${unitLabel}`}
          disabled={value <= min}
          onClick={() => onChange(value - 1)}
        >
          <MinusIcon />
        </button>
        <span className={styles.value} aria-live="polite">
          {value}
          <span className="visually-hidden"> {unit}</span>
        </span>
        <button
          type="button"
          className={styles.button}
          aria-label={`Ajouter une ${unitLabel}`}
          disabled={value >= max}
          onClick={() => onChange(value + 1)}
        >
          <PlusIcon />
        </button>
      </div>
    </div>
  );
}
