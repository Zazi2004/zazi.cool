import { useSyncExternalStore, type MouseEvent } from "react";

// A minimal client-side router: the app has a handful of routes and no need for a
// library. The server answers index.html for every one of them.

export type Route =
  | { name: "recipes" }
  | { name: "recipeNew" }
  | { name: "recipe"; id: number }
  | { name: "recipeEdit"; id: number }
  | { name: "shopping" }
  | { name: "ingredients" }
  | { name: "login" }
  | { name: "notFound" };

/** The three tabs of the navigation (spec §5). */
export type Tab = "recipes" | "shopping" | "ingredients";

const idPattern = /^[1-9]\d*$/;

export function matchRoute(path: string): Route {
  const parts = path.split("/").filter(Boolean);
  const [first, second, third] = parts;
  if (first === undefined) return { name: "recipes" };
  if (parts.length === 1) {
    if (first === "shopping") return { name: "shopping" };
    if (first === "ingredients") return { name: "ingredients" };
    if (first === "login") return { name: "login" };
  }
  if (first === "recipes" && second !== undefined) {
    if (parts.length === 2 && second === "new") return { name: "recipeNew" };
    if (idPattern.test(second)) {
      const id = Number(second);
      if (parts.length === 2) return { name: "recipe", id };
      if (parts.length === 3 && third === "edit") return { name: "recipeEdit", id };
    }
  }
  return { name: "notFound" };
}

/** The tab a route belongs to: the recipe screens live under « Recettes ». */
export function tabOf(route: Route): Tab | null {
  switch (route.name) {
    case "recipes":
    case "recipeNew":
    case "recipe":
    case "recipeEdit":
      return "recipes";
    case "shopping":
      return "shopping";
    case "ingredients":
      return "ingredients";
    default:
      return null;
  }
}

const changeEvent = "menus:navigate";

/**
 * Asked before every navigation inside the app; returns false to stay (the recipe form
 * with unsaved changes asks first). The browser's back button is not covered: it
 * cannot be intercepted reliably (T8).
 */
export type LeaveGuard = (to: string) => boolean;

let leaveGuard: LeaveGuard | null = null;

/** Installs the guard, or removes it with null. */
export function setLeaveGuard(guard: LeaveGuard | null) {
  leaveGuard = guard;
}

/** `force` skips the guard: leaving after a save, or after « Quitter sans enregistrer ». */
export function navigate(to: string, options: { replace?: boolean; force?: boolean } = {}) {
  if (to === window.location.pathname) return;
  if (!options.force && leaveGuard && !leaveGuard(to)) return;
  if (options.replace) window.history.replaceState(null, "", to);
  else window.history.pushState(null, "", to);
  window.dispatchEvent(new Event(changeEvent));
}

function subscribe(onChange: () => void) {
  window.addEventListener("popstate", onChange);
  window.addEventListener(changeEvent, onChange);
  return () => {
    window.removeEventListener("popstate", onChange);
    window.removeEventListener(changeEvent, onChange);
  };
}

/** The current path, re-rendering the caller whenever it changes. */
export function usePath(): string {
  return useSyncExternalStore(subscribe, () => window.location.pathname);
}

/**
 * Click handler of an internal link: navigates without reloading the page, but leaves
 * a modified click (new tab, new window…) to the browser.
 */
export function followLink(e: MouseEvent<HTMLAnchorElement>, to: string) {
  if (e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
  e.preventDefault();
  navigate(to);
}
