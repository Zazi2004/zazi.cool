import { useEffect } from "react";
import styles from "./Toast.module.css";

/** How long a message stays on screen (DESIGN §3 « Toast »: about 2.5 s). */
export const toastDuration = 2500;

export interface ToastMessage {
  /** Changes for each message, so the same text shown twice restarts the timer. */
  id: number;
  text: string;
}

interface ToastProps {
  message: ToastMessage | null;
  onDone: () => void;
  className?: string;
}

/**
 * Short confirmation (« Liste copiée »). The `role="status"` region stays in the page
 * even when empty: screen readers only announce text added to a live region that
 * already exists.
 */
export function Toast({ message, onDone, className }: ToastProps) {
  useEffect(() => {
    if (!message) return;
    const timer = window.setTimeout(onDone, toastDuration);
    return () => window.clearTimeout(timer);
  }, [message, onDone]);

  return (
    <div role="status" className={[styles.region, className].filter(Boolean).join(" ")}>
      {message && (
        <div key={message.id} className={styles.toast}>
          <svg
            width="20"
            height="20"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="3"
            strokeLinecap="square"
            strokeLinejoin="miter"
            aria-hidden="true"
          >
            <path d="M5 12.5l4.5 4.5L19 7.5" />
          </svg>
          <span>{message.text}</span>
        </div>
      )}
    </div>
  );
}
