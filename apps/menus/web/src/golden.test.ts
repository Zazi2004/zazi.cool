import { describe, expect, it } from "vitest";
import sessionGolden from "./golden/session.json";
import type { Session } from "./types";

// JSON imports widen string literals to `string`; this maps a type to that widened shape
// so the golden files can be checked against the real types with `satisfies`.
type Widen<T> = T extends string
  ? string
  : T extends number
    ? number
    : T extends boolean
      ? boolean
      : T extends null
        ? null
        : T extends readonly (infer U)[]
          ? Widen<U>[]
          : { [K in keyof T]: Widen<T[K]> };

// Same keys on both sides: `satisfies` alone would accept a field the type lacks.
type SameKeys<A, B> = [keyof A] extends [keyof B]
  ? [keyof B] extends [keyof A]
    ? true
    : never
  : never;
const same = <A, B>(_: SameKeys<A, B>) => undefined;

const session = sessionGolden satisfies Widen<Session>;
same<typeof sessionGolden, Session>(true);

// The checks above are compile-time (tsc runs before vitest in `npm test`); these make
// sure the files are loaded and carry what the screens rely on.
describe("golden files", () => {
  it("Session", () => {
    expect(session.authenticated).toBe(true);
  });
});
