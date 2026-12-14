import { describe, expect, it } from "vitest";
import { latest } from "./latest";

describe("latest", () => {
  it("keeps the only request", () => {
    const l = latest();
    const a = l.start();
    expect(l.isLatest(a)).toBe(true);
  });

  it("drops an older answer that arrives after a newer one", () => {
    const l = latest();
    const five = l.start();
    const six = l.start();
    // The answer for 6 arrives first, then the one for 5.
    expect(l.isLatest(six)).toBe(true);
    expect(l.isLatest(five)).toBe(false);
  });

  it("drops every answer but the last of a quick series", () => {
    const l = latest();
    const tickets = [l.start(), l.start(), l.start(), l.start()];
    expect(tickets.map((t) => l.isLatest(t))).toEqual([false, false, false, true]);
  });

  it("keeps separate counters per instance", () => {
    const a = latest();
    const b = latest();
    const ta = a.start();
    b.start();
    b.start();
    expect(a.isLatest(ta)).toBe(true);
  });
});
