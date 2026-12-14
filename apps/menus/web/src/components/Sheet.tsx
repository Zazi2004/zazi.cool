import { useEffect, useId, useRef, type ReactNode, type RefObject } from "react";
import { IconButton } from "./IconButton";
import styles from "./Sheet.module.css";

interface SheetProps {
  open: boolean;
  /** Called whenever the sheet closes: Escape, a tap on the scrim, the close button. */
  onClose: () => void;
  /** Title of the sheet, also its accessible name. */
  title: string;
  /** Shows a × button next to the title, with this label (« Fermer »). */
  closeLabel?: string;
  /** The <dialog>, to close it from the content (the focus then goes back to the opener). */
  dialogRef?: RefObject<HTMLDialogElement | null>;
  children: ReactNode;
}

function CloseIcon() {
  return (
    <svg
      width="22"
      height="22"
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
  );
}

/**
 * Bottom sheet of DESIGN §2, used for every confirmation (no centered modal). A native
 * <dialog> opened with showModal() traps the focus, closes on Escape and gives the focus
 * back to the button that opened it. An element marked `data-autofocus` gets the focus
 * when the sheet opens (otherwise its first focusable element).
 */
export function Sheet({ open, onClose, title, closeLabel, dialogRef, children }: SheetProps) {
  const dialog = useRef<HTMLDialogElement | null>(null);
  const titleId = useId();

  useEffect(() => {
    const el = dialog.current;
    if (!el) return;
    if (open && !el.open) {
      el.showModal();
      // The safe choice takes the focus when there is one: Enter must not confirm a
      // deletion by accident.
      el.querySelector<HTMLElement>("[data-autofocus]")?.focus();
    }
    if (!open && el.open) el.close();
  }, [open]);

  return (
    <dialog
      ref={(el) => {
        dialog.current = el;
        if (dialogRef) dialogRef.current = el;
      }}
      className={styles.sheet}
      aria-labelledby={titleId}
      onClose={onClose}
      // A click on the dialog itself, not on its content, is a click on the scrim.
      onClick={(e) => e.target === dialog.current && dialog.current?.close()}
    >
      <div className={styles.content}>
        <span className={styles.grip} aria-hidden="true" />
        <div className={styles.head}>
          <h2 id={titleId} className={styles.title}>
            {title}
          </h2>
          {closeLabel && (
            <IconButton
              label={closeLabel}
              icon={<CloseIcon />}
              onClick={() => dialog.current?.close()}
            />
          )}
        </div>
        {children}
      </div>
    </dialog>
  );
}
