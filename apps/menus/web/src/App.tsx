import { useEffect, useState, type MouseEvent } from "react";
import { hasSession, logout } from "./api";
import { Button } from "./components/Button";
import { ErrorBanner } from "./components/ErrorBanner";
import { TabBar } from "./components/TabBar";
import { matchRoute, navigate, tabOf, usePath, type Route } from "./router";
import { LoginScreen } from "./screens/LoginScreen";
import { NotFoundScreen, PlaceholderScreen } from "./screens/PlaceholderScreen";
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

  async function signOut() {
    try {
      await logout();
    } finally {
      // Even if the call failed, the screen must not pretend to be signed in.
      setAuth("out");
    }
  }

  function goHome(e: MouseEvent<HTMLAnchorElement>) {
    if (e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
    e.preventDefault();
    navigate("/");
  }

  return (
    <>
      <header className={styles.header}>
        <div className={styles.headerInner}>
          <a href="/" className={styles.brand} onClick={goHome}>
            <img className={styles.brandIcon} src={icon} alt="" width={36} height={36} />
            Menus
          </a>
          <TabBar current={tabOf(route)} />
        </div>
      </header>
      <main className={styles.main}>
        <Screen route={route} onSignOut={signOut} />
      </main>
    </>
  );
}

/** The screen of a route; each one comes with its own task (T4 to T12). */
function Screen({ route, onSignOut }: { route: Route; onSignOut: () => void }) {
  switch (route.name) {
    case "recipes":
      return <PlaceholderScreen title="Recettes" />;
    case "recipeNew":
      return <PlaceholderScreen title="Nouvelle recette" />;
    case "recipe":
      return <PlaceholderScreen title="Recette" />;
    case "recipeEdit":
      return <PlaceholderScreen title="Modifier la recette" />;
    case "shopping":
      return <PlaceholderScreen title="Courses" />;
    case "ingredients":
      return (
        <PlaceholderScreen title="Ingrédients">
          <button type="button" className={styles.logout} onClick={onSignOut}>
            Se déconnecter
          </button>
        </PlaceholderScreen>
      );
    case "login":
      // Signed in: the effect above leaves /login for /.
      return null;
    case "notFound":
      return <NotFoundScreen />;
  }
}
