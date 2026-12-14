import styles from "./Tag.module.css";

/** Read-only tag of a recipe page (DESIGN §2): shown in capitals, stored as typed. */
export function Tag({ label }: { label: string }) {
  return <li className={styles.tag}>{label}</li>;
}

/** The tags of a recipe, as a list. */
export function TagList({ tags, className }: { tags: readonly string[]; className?: string }) {
  if (tags.length === 0) return null;
  return (
    <ul className={[styles.list, className].filter(Boolean).join(" ")} aria-label="Étiquettes">
      {tags.map((t) => (
        <Tag key={t} label={t} />
      ))}
    </ul>
  );
}
