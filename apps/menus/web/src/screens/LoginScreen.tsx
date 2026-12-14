import { useState, type FormEvent } from "react";
import { login } from "../api";
import { Button } from "../components/Button";
import { TextField } from "../components/TextField";
import { loginError, type LoginError } from "../lib/loginError";
import icon from "../assets/menus-icon.svg";
import styles from "./LoginScreen.module.css";

/** Login screen (spec §5, DESIGN §4 « Connexion »): one password field, no TabBar. */
export function LoginScreen({ onSuccess }: { onSuccess: () => void }) {
  const [password, setPassword] = useState("");
  const [error, setError] = useState<LoginError | null>(null);
  const [pending, setPending] = useState(false);

  async function submit(e: FormEvent) {
    e.preventDefault();
    setPending(true);
    setError(null);
    try {
      await login(password);
      onSuccess();
    } catch (err) {
      setError(loginError(err));
      setPending(false);
    }
  }

  function edit(value: string) {
    setPassword(value);
    // A new password lifts the block; the server still has the last word.
    if (error?.blocked) setError(null);
  }

  return (
    <main className={styles.screen}>
      <div className={styles.brand}>
        <img className={styles.logo} src={icon} alt="" width={88} height={88} />
        <h1 className={styles.title}>Menus</h1>
        <p className={styles.tagline}>Tes recettes et ta liste de courses.</p>
      </div>
      <form className={styles.form} onSubmit={submit}>
        {/* Password managers expect an identifier next to the password. */}
        <input type="text" name="username" autoComplete="username" hidden />
        <TextField
          label="Mot de passe"
          type="password"
          autoComplete="current-password"
          autoFocus
          required
          value={password}
          onChange={(e) => edit(e.target.value)}
          error={error?.message}
        />
        <Button type="submit" shadow fullWidth disabled={pending || error?.blocked}>
          Se connecter
        </Button>
      </form>
    </main>
  );
}
