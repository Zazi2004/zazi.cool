import { useEffect, useRef, type ReactNode } from "react";
import styles from "./Sheet.module.css";

interface SheetProps {
  open: boolean;
  /** Called when the sheet closes by itself: Escape, a tap on the scrim. */
  onClose: () => void;
  /** Title of the sheet, also its accessible name. */
  title: string;
  children: ReactNode;
}

/**
 * Bottom sheet of DESIGN §2, used for every confirmation (no centered modal). A native
 * <dialog> opened with showModal() traps the focus, closes on Escape and gives the focus
 * back to the button that opened it. An element marked `data-autofocus` gets the focus
 * when the sheet opens (otherwise its first button).
 */
export function Sheet({ open, onClose, title, children }: SheetProps) {
  const dialog = useRef<HTMLDialogElement>(null);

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
      ref={dialog}
      className={styles.sheet}
      aria-labelledby="sheet-title"
      onClose={onClose}
      // A click on the dialog itself, not on its content, is a click on the scrim.
      onClick={(e) => e.target === dialog.current && dialog.current?.close()}
    >
      <div className={styles.content}>
        <span className={styles.grip} aria-hidden="true" />
        <h2 id="sheet-title" className={styles.title}>
          {title}
        </h2>
        {children}
      </div>
    </dialog>
  );
}
