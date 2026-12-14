import { useId, useState, type InputHTMLAttributes, type KeyboardEvent } from "react";
import styles from "./Combobox.module.css";

export interface ComboOption {
  /** Unique among the options. */
  key: string;
  label: string;
  /** « Créer « … » »: shown with a + and in its own style. */
  create?: boolean;
}

interface ComboboxProps extends Omit<
  InputHTMLAttributes<HTMLInputElement>,
  "value" | "onChange" | "role" | "onKeyDown"
> {
  value: string;
  onChange: (text: string) => void;
  options: readonly ComboOption[];
  onPick: (option: ComboOption) => void;
  /** Enter with no option highlighted (the tags create the text typed). */
  onEnter?: (text: string) => void;
  /** Name of the list for screen readers (« Ingrédients existants »). */
  listLabel: string;
  /** Highlight the first option as soon as the list opens, so Enter picks it. */
  autoHighlight?: boolean;
  /** Extra class of the list (the tag field floats it under its box). */
  listClassName?: string;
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
 * Text field with a list of suggestions (WAI-ARIA 1.2 combobox): the focus stays in the
 * field, ↑ / ↓ move the highlighted option (aria-activedescendant), Enter picks it,
 * Escape closes the list without closing the sheet around it.
 */
export function Combobox({
  value,
  onChange,
  options,
  onPick,
  onEnter,
  listLabel,
  autoHighlight = false,
  listClassName,
  className,
  onBlur,
  onFocus,
  ...rest
}: ComboboxProps) {
  const listId = useId();
  const [focused, setFocused] = useState(false);
  const [closed, setClosed] = useState(false);
  const [active, setActive] = useState(-1);

  const open = focused && !closed && value.trim() !== "" && options.length > 0;
  // Keep the highlight inside the list when it shrinks; start on the first option if asked.
  const current = !open
    ? -1
    : active >= options.length
      ? options.length - 1
      : active < 0 && autoHighlight
        ? 0
        : active;

  function pick(option: ComboOption) {
    onPick(option);
    setActive(-1);
    setClosed(true);
  }

  function onKeyDown(e: KeyboardEvent<HTMLInputElement>) {
    switch (e.key) {
      case "ArrowDown":
        e.preventDefault();
        setClosed(false);
        setActive(Math.min(current + 1, options.length - 1));
        break;
      case "ArrowUp":
        e.preventDefault();
        setActive(Math.max(current - 1, autoHighlight ? 0 : -1));
        break;
      case "Enter": {
        const option = current >= 0 ? options[current] : undefined;
        if (option) {
          e.preventDefault();
          pick(option);
        } else if (onEnter) {
          e.preventDefault();
          onEnter(value);
          setActive(-1);
        }
        break;
      }
      case "Escape":
        if (open) {
          // Close the list only: the dialog around must stay open.
          e.preventDefault();
          e.stopPropagation();
          setClosed(true);
        }
        break;
    }
  }

  const optionId = (i: number) => `${listId}-${i}`;

  return (
    <div className={[styles.combo, className].filter(Boolean).join(" ")}>
      <input
        type="text"
        role="combobox"
        aria-autocomplete="list"
        aria-expanded={open}
        aria-controls={listId}
        aria-activedescendant={current >= 0 ? optionId(current) : undefined}
        autoComplete="off"
        value={value}
        onChange={(e) => {
          onChange(e.target.value);
          setClosed(false);
          setActive(-1);
        }}
        onKeyDown={onKeyDown}
        onFocus={(e) => {
          setFocused(true);
          onFocus?.(e);
        }}
        onBlur={(e) => {
          setFocused(false);
          setActive(-1);
          onBlur?.(e);
        }}
        {...rest}
      />
      <ul
        id={listId}
        role="listbox"
        aria-label={listLabel}
        className={[styles.list, listClassName].filter(Boolean).join(" ")}
        hidden={!open}
      >
        {options.map((option, i) => (
          <li
            key={option.key}
            id={optionId(i)}
            role="option"
            aria-selected={i === current}
            className={[styles.option, option.create && styles.create].filter(Boolean).join(" ")}
            // mousedown, not click: the field must keep the focus (and the list stay open).
            onMouseDown={(e) => {
              e.preventDefault();
              pick(option);
            }}
          >
            {option.create && <PlusIcon />}
            {option.label}
          </li>
        ))}
      </ul>
    </div>
  );
}
