import { describe, expect, it } from "vitest";
import { formatMacro, hasMacros } from "./macros";

const none = { kcal: null, protein: null, carbs: null, fat: null };

describe("hasMacros", () => {
  it("is false when the four values are missing", () => {
    expect(hasMacros(none)).toBe(false);
  });

  it("is true as soon as one value is given, zero included", () => {
    expect(hasMacros({ ...none, fat: 0 })).toBe(true);
    expect(hasMacros({ ...none, kcal: 420 })).toBe(true);
  });
});

describe("formatMacro", () => {
  it.each([
    [420, "", "420"],
    [18, "g", "18 g"],
    [22.5, "g", "22,5 g"],
    [0, "g", "0 g"],
    [1200, "", "1 200"],
    [null, "g", "—"],
  ])("%s %s → %s", (value, unit, want) => {
    expect(formatMacro(value, unit)).toBe(want);
  });
});
