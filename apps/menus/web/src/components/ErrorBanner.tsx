import styles from "./ErrorBanner.module.css";

interface ErrorBannerProps {
  /** Referenced by aria-describedby of the field in error. */
  id?: string;
  children: string;
}

/** Yellow error banner of DESIGN §2: an icon and a text, never the color alone. */
export function ErrorBanner({ id, children }: ErrorBannerProps) {
  return (
    <p id={id} role="alert" className={styles.banner}>
      <svg
        className={styles.icon}
        width="18"
        height="18"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="2.4"
        strokeLinecap="square"
        strokeLinejoin="miter"
        aria-hidden="true"
      >
        <path d="M12 4l9 16H3z" />
        <path d="M12 10v4M12 17v.5" />
      </svg>
      <span>{children}</span>
    </p>
  );
}
