import type { ReactNode } from "react";
import styles from "./PlaceholderScreen.module.css";

/**
 * Stand-in for a screen built by a later task: its title, and nothing else yet.
 * Removed once every screen exists.
 */
export function PlaceholderScreen({ title, children }: { title: string; children?: ReactNode }) {
  return (
    <div className={styles.screen}>
      <h1 className={styles.title}>{title}</h1>
      {children}
    </div>
  );
}

export function NotFoundScreen() {
  return (
    <PlaceholderScreen title="Page introuvable">
      <p className={styles.text}>
        Cette page n'existe pas. <a href="/">Retour aux recettes</a>
      </p>
    </PlaceholderScreen>
  );
}
