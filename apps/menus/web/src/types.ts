// Types of the JSON API (spec §7), word for word. The Go handlers produce this shape;
// the golden files in src/golden/ (written by the Go tests) are checked against these
// types in golden.test.ts, so a field renamed on one side only fails the build.

/** Body of every error response: a stable code and a French message to show as is. */
export interface ApiErrorBody {
  error: string;
  message: string;
}

/** GET /api/session, reached only with a valid session (401 otherwise). */
export interface Session {
  authenticated: boolean;
}
