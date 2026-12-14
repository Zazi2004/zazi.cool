import type { RefObject } from "react";
import { IconButton } from "./IconButton";
import { ArrowIcon } from "./IngredientRowEditor";
import styles from "./StepEditor.module.css";

interface StepEditorProps {
  text: string;
  /** 1-based. */
  number: number;
  isFirst: boolean;
  isLast: boolean;
  onChange: (text: string) => void;
  onMove: (delta: -1 | 1) => void;
  onRemove: () => void;
  textareaRef?: RefObject<HTMLTextAreaElement | null>;
}

function TrashIcon() {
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
      <path d="M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13" />
    </svg>
  );
}

/** A numbered step of the form: its text, then ↑ / ↓ / × (DESIGN §2). */
export function StepEditor({
  text,
  number,
  isFirst,
  isLast,
  onChange,
  onMove,
  onRemove,
  textareaRef,
}: StepEditorProps) {
  return (
    <li className={styles.step}>
      <div className={styles.main}>
        <span className={styles.number} aria-hidden="true">
          {number}
        </span>
        <label className={styles.label}>
          <span className="visually-hidden">Étape {number}</span>
          <textarea
            ref={textareaRef}
            className={styles.text}
            rows={3}
            maxLength={2000}
            value={text}
            onChange={(e) => onChange(e.target.value)}
          />
        </label>
      </div>
      <div className={styles.actions}>
        <IconButton
          label={`Monter l’étape ${number}`}
          icon={<ArrowIcon up />}
          disabled={isFirst}
          onClick={() => onMove(-1)}
        />
        <IconButton
          label={`Descendre l’étape ${number}`}
          icon={<ArrowIcon up={false} />}
          disabled={isLast}
          onClick={() => onMove(1)}
        />
        <IconButton label={`Supprimer l’étape ${number}`} icon={<TrashIcon />} onClick={onRemove} />
      </div>
    </li>
  );
}
