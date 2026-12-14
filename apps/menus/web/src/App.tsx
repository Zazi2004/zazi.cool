import { useEffect, useState } from "react";
import { hasSession, logout } from "./api";
import { Button } from "./components/Button";
import { ErrorBanner } from "./components/ErrorBanner";
import { TabBar } from "./components/TabBar";
import { selection, useSelection } from "./lib/selection";
import { followLink, matchRoute, navigate, tabOf, usePath, type Route } from "./router";
import { IngredientsScreen } from "./screens/IngredientsScreen";
import { LoginScreen } from "./screens/LoginScreen";
import { RecipeFormScreen } from "./screens/RecipeFormScreen";
import { RecipeScreen } from "./screens/RecipeScreen";
import { RecipesScreen } from "./screens/RecipesScreen";
import { ShoppingScreen } from "./screens/ShoppingScreen";
import { NotFoundScreen } from "./screens/PlaceholderScreen";
import icon from "./assets/menus-icon.svg";
import styles from "./App.module.css";

type Auth = "loading" | "in" | "out" | "error";

/**
 * The app shell: checks the session at startup, shows the login screen without one,
 * and otherwise the current screen with the TabBar (DESIGN §4 « Bureau » for the top
 * bar on a computer).
 */
export function App() {
  const route = matchRoute(usePath());
  const [auth, setAuth] = useState<Auth>("loading");
  const { list } = useSelection();

  useEffect(() => {
    let current = true;
    hasSession().then(
      (ok) => current && setAuth(ok ? "in" : "out"),
      () => current && setAuth("error"),
    );
    return () => {
      current = false;
    };
  }, []);

  useEffect(() => {
    if (auth === "out" && route.name !== "login") navigate("/login", { replace: true });
    if (auth === "in" && route.name === "login") navigate("/", { replace: true });
  }, [auth, route.name]);

  // The selection is shared between devices (CA12): load it once signed in, and again
  // whenever the app comes back to the foreground.
  useEffect(() => {
    if (auth !== "in") return;
    void selection.refresh();
    function onVisible() {
      if (document.visibilityState === "visible") void selection.refresh();
    }
    document.addEventListener("visibilitychange", onVisible);
    return () => document.removeEventListener("visibilitychange", onVisible);
  }, [auth]);

  if (auth === "loading") return <main className={styles.center} aria-busy="true" />;
  if (auth === "error") {
    return (
      <main className={styles.center}>
        <ErrorBanner>Impossible de joindre le serveur.</ErrorBanner>
        <Button variant="secondary" size="md" onClick={() => window.location.reload()}>
          Réessayer
        </Button>
      </main>
    );
  }
  if (auth === "out") {
    return route.name === "login" ? <LoginScreen onSuccess={() => setAuth("in")} /> : null;
  }

  const inForm = route.name === "recipeNew" || route.name === "recipeEdit";

  async function signOut() {
    try {
      await logout();
    } finally {
      // Even if the call failed, the screen must not pretend to be signed in.
      setAuth("out");
    }
  }

  return (
    <>
      <header className={styles.header}>
        <div className={styles.headerInner}>
          <a href="/" className={styles.brand} onClick={(e) => followLink(e, "/")}>
            <img className={styles.brandIcon} src={icon} alt="" width={36} height={36} />
            Menus
          </a>
          {/* The form has its own bars on a phone: the TabBar would hide « Enregistrer ». */}
          <div className={inForm ? styles.tabsOutOfForm : undefined}>
            <TabBar current={tabOf(route)} selected={list?.recipes.length ?? 0} />
          </div>
        </div>
      </header>
      <main className={[styles.main, inForm && styles.formMain].filter(Boolean).join(" ")}>
        <Screen route={route} onSignOut={signOut} />
      </main>
    </>
  );
}

/** The screen of a route; each one comes with its own task (T4 to T12). */
function Screen({ route, onSignOut }: { route: Route; onSignOut: () => void }) {
  switch (route.name) {
    case "recipes":
      return <RecipesScreen />;
    case "recipeNew":
      return <RecipeFormScreen key="new" />;
    case "recipe":
      // The key resets the screen when going from one recipe to another.
      return <RecipeScreen key={route.id} id={route.id} />;
    case "recipeEdit":
      return <RecipeFormScreen key={`edit-${route.id}`} id={route.id} />;
    case "shopping":
      return <ShoppingScreen />;
    case "ingredients":
      return <IngredientsScreen onSignOut={onSignOut} />;
    case "login":
      // Signed in: the effect above leaves /login for /.
      return null;
    case "notFound":
      return <NotFoundScreen />;
  }
}
