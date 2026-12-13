import { ApiError } from "../api";

/** What the login screen shows after a failed attempt (DESIGN §4 « Connexion »). */
export interface LoginError {
  message: string;
  /** Too many attempts: the button stays disabled until the password is edited. */
  blocked: boolean;
}

export const badPasswordMessage = "Mot de passe incorrect.";
export const blockedMessage = "Trop de tentatives. Réessaie dans quelques minutes.";

/** Maps a failed login to its message; the texts of the design win over the server's. */
export function loginError(err: unknown): LoginError {
  if (err instanceof ApiError) {
    if (err.status === 401) return { message: badPasswordMessage, blocked: false };
    if (err.status === 429) return { message: blockedMessage, blocked: true };
    return { message: err.message, blocked: false };
  }
  return { message: "Une erreur est survenue. Réessaie.", blocked: false };
}
