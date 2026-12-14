import { frenchSpaces, shortcutFallback, shortcutSteps } from "../lib/shortcut";
import { Sheet } from "./Sheet";
import styles from "./ShortcutSheet.module.css";

interface ShortcutSheetProps {
  open: boolean;
  onClose: () => void;
  /** Read from shortcutUrl, so it is the name the button calls (SHORTCUT_NAME). */
  name: string;
}

/**
 * « Configurer le Raccourci » (spec §5 « Raccourci Apple »): the README's steps inside the
 * app, since the repository is private and a GitHub link would not open on the iPhone.
 */
export function ShortcutSheet({ open, onClose, name }: ShortcutSheetProps) {
  return (
    <Sheet open={open} onClose={onClose} title="Configurer le Raccourci" closeLabel="Fermer">
      <p className={styles.intro}>
        {frenchSpaces(
          `« Envoyer vers Rappels » ouvre le Raccourci « ${name} », qui ajoute un rappel par article dans la liste « Courses ». À créer une fois sur l’iPhone :`,
        )}
      </p>
      <ol className={styles.steps}>
        {shortcutSteps(name).map((step, i) => (
          <li key={i} className={styles.step}>
            <span className={styles.number} aria-hidden="true">
              {i + 1}
            </span>
            <span>{step}</span>
          </li>
        ))}
      </ol>
      <p className={styles.fallback}>{shortcutFallback}</p>
    </Sheet>
  );
}
