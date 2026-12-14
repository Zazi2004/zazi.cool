import { formatMacro, macroCells } from "../lib/macros";
import type { Macros } from "../types";
import styles from "./MacrosBlock.module.css";

/** The four values of one serving (DESIGN §2); hide it when `hasMacros` is false. */
export function MacrosBlock({ macros }: { macros: Macros }) {
  return (
    <dl className={styles.block}>
      {macroCells.map(({ key, label, unit }) => (
        <div key={key} className={styles.cell}>
          <dt className={styles.label}>{label}</dt>
          <dd className={styles.value}>{formatMacro(macros[key], unit)}</dd>
        </div>
      ))}
    </dl>
  );
}
