import styles from "./TopBar.module.css";

interface TopBarProps {
  title: string;
  onCancel: () => void;
}

/** Bar of the recipe form (DESIGN §2): « Annuler » on the left, the title in the middle. */
export function TopBar({ title, onCancel }: TopBarProps) {
  return (
    <div className={styles.bar}>
      <div className={styles.side}>
        <button type="button" className={styles.cancel} onClick={onCancel}>
          Annuler
        </button>
      </div>
      <h1 className={styles.title}>{title}</h1>
      <div className={styles.side} />
    </div>
  );
}
