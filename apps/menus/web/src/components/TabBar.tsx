import type { MouseEvent, ReactNode } from "react";
import { navigate, type Tab } from "../router";
import styles from "./TabBar.module.css";

// Icons of the mockups, drawn with the text color of the tab.
const iconProps = {
  width: 22,
  height: 22,
  viewBox: "0 0 24 24",
  fill: "none",
  stroke: "currentColor",
  strokeWidth: 2.2,
  strokeLinecap: "square",
  strokeLinejoin: "miter",
  "aria-hidden": true,
} as const;

const tabs: { tab: Tab; href: string; label: string; icon: ReactNode }[] = [
  {
    tab: "recipes",
    href: "/",
    label: "Recettes",
    icon: (
      <svg {...iconProps}>
        <path d="M4 5.5A2.5 2.5 0 0 1 6.5 3H20v15H6.5A2.5 2.5 0 0 0 4 20.5z" />
        <path d="M4 20.5A2.5 2.5 0 0 0 6.5 23H20v-5" />
      </svg>
    ),
  },
  {
    tab: "shopping",
    href: "/shopping",
    label: "Courses",
    icon: (
      <svg {...iconProps}>
        <path d="M9 6h11M9 12h11M9 18h11" />
        <path d="M4 6l1 1 2-2M4 12l1 1 2-2M4 18l1 1 2-2" />
      </svg>
    ),
  },
  {
    tab: "ingredients",
    href: "/ingredients",
    label: "Ingrédients",
    icon: (
      <svg {...iconProps}>
        <path d="M5 19c0-9 6-14 15-14 0 9-5 15-14 15z" />
        <path d="M5 19l8-8" />
      </svg>
    ),
  },
];

/**
 * The three tabs of spec §5: at the bottom of the screen on a phone, in the top bar
 * on a computer (from 1 000 px). The badge of « Courses » comes with T12.
 */
export function TabBar({ current }: { current: Tab | null }) {
  function go(e: MouseEvent<HTMLAnchorElement>, href: string) {
    // Let the browser handle new-tab clicks; navigate in place otherwise.
    if (e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
    e.preventDefault();
    navigate(href);
  }

  return (
    <nav className={styles.tabBar} aria-label="Navigation principale">
      {tabs.map(({ tab, href, label, icon }) => (
        <a
          key={tab}
          href={href}
          className={styles.tab}
          aria-current={tab === current ? "page" : undefined}
          onClick={(e) => go(e, href)}
        >
          <span className={styles.icon}>{icon}</span>
          <span>{label}</span>
        </a>
      ))}
    </nav>
  );
}
