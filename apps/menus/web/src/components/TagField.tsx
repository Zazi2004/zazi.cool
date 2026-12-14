import { useId, useState } from "react";
import { fold } from "../lib/fold";
import { MAX_TAGS, addTag } from "../lib/recipeForm";
import { suggest } from "../lib/suggest";
import { Combobox, type ComboOption } from "./Combobox";
import { ErrorBanner } from "./ErrorBanner";
import styles from "./TagField.module.css";

interface TagFieldProps {
  tags: readonly string[];
  onChange: (tags: string[]) => void;
  /** Every tag in use (union of the recipes'), for the autocompletion. */
  known: readonly string[];
  error?: string | null;
}

function CrossIcon() {
  return (
    <svg
      width="16"
      height="16"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2.8"
      strokeLinecap="square"
      strokeLinejoin="miter"
      aria-hidden="true"
    >
      <path d="M6 6l12 12M18 6L6 18" />
    </svg>
  );
}

/**
 * Tags of the form (DESIGN §5): removable chips, then a field that suggests the tags
 * that exist; Enter creates the text typed. 10 tags at most.
 */
export function TagField({ tags, onChange, known, error }: TagFieldProps) {
  const id = useId();
  const [text, setText] = useState("");
  const full = tags.length >= MAX_TAGS;
  const { matches, create } = suggest(known, text, { exclude: tags });
  const options: ComboOption[] = [
    ...matches.map((m) => ({ key: `m-${fold(m)}`, label: m })),
    ...(create ? [{ key: "create", label: `Créer « ${create} »`, create: true }] : []),
  ];

  function add(tag: string) {
    onChange(addTag(tags, tag));
    setText("");
  }

  const hintId = `${id}-hint`;
  const errorId = `${id}-error`;

  return (
    <div className={styles.field}>
      <label htmlFor={id} className={styles.label}>
        Étiquettes
      </label>
      <div className={styles.box} data-invalid={error ? true : undefined}>
        {tags.map((tag) => (
          <span key={tag} className={styles.chip}>
            {tag}
            <button
              type="button"
              className={styles.remove}
              aria-label={`Retirer l’étiquette ${tag}`}
              onClick={() => onChange(tags.filter((t) => t !== tag))}
            >
              <CrossIcon />
            </button>
          </span>
        ))}
        <Combobox
          id={id}
          className={styles.combo}
          listClassName={styles.list}
          listLabel="Étiquettes proposées"
          value={text}
          onChange={setText}
          options={options}
          onPick={(o) => add(o.create ? (create ?? "") : o.label)}
          onEnter={add}
          placeholder={full ? "" : "Ajouter…"}
          disabled={full}
          maxLength={30}
          aria-invalid={error ? true : undefined}
          aria-describedby={[hintId, error && errorId].filter(Boolean).join(" ")}
        />
      </div>
      <p id={hintId} className={styles.hint}>
        {full ? `${MAX_TAGS} étiquettes au plus.` : "Entrée crée une nouvelle étiquette."}
      </p>
      {error && <ErrorBanner id={errorId}>{error}</ErrorBanner>}
    </div>
  );
}
