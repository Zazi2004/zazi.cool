import { describe, expect, it } from "vitest";
import {
  parseQuantity,
  quantityFormatError,
  quantityLabel,
  quantityPositiveError,
  quantityText,
} from "./quantity";

describe("parseQuantity", () => {
  it.each([
    ["1,5", 1.5],
    ["1.5", 1.5],
    ["1/2", 0.5],
    ["1 1/2", 1.5],
    ["  2  ", 2],
    [" 1   1/2 ", 1.5],
    ["200", 200],
    [",5", 0.5],
    ["0,125", 0.125],
    ["3/4", 0.75],
    ["100000", 100000],
    // Bounds and decimals are Go's: the front lets them through.
    ["100001", 100001],
    ["0,1234", 0.1234],
  ])("%j → %d", (text, want) => {
    expect(parseQuantity(text)).toEqual({ ok: true, value: want });
  });

  it.each(["", "   "])("%j → no quantity", (text) => {
    expect(parseQuantity(text)).toEqual({ ok: true, value: null });
  });

  it.each([
    ["0", quantityPositiveError],
    ["0,0", quantityPositiveError],
    ["0/3", quantityPositiveError],
    ["-1", quantityPositiveError],
    ["-1/2", quantityPositiveError],
    ["1/0", quantityFormatError],
    ["1 1/0", quantityFormatError],
    ["abc", quantityFormatError],
    ["1,5 g", quantityFormatError],
    ["1,2,3", quantityFormatError],
    ["1/2/3", quantityFormatError],
    ["1e3", quantityFormatError],
    ["½", quantityFormatError],
  ])("%j → error", (text, error) => {
    expect(parseQuantity(text)).toEqual({ ok: false, error });
  });
});

describe("quantityText", () => {
  it.each([
    [null, ""],
    [0.5, "0,5"],
    [200, "200"],
    [1250, "1250"],
    [0.125, "0,125"],
  ])("%s → %j", (value, want) => {
    expect(quantityText(value)).toBe(want);
  });
});

describe("quantityLabel", () => {
  it.each([
    [200, "g", "200 g"],
    [1, "piece", "1 pièce"],
    [0.5, "piece", "0,5 pièce"],
    [2, "piece", "2 pièces"],
    [1.5, "pinch", "1,5 pincée"],
    [2, "tbsp", "2 c. à soupe"],
    [40, "cl", "40 cl"],
    [null, null, ""],
  ] as const)("%s %s → %j", (value, unit, want) => {
    expect(quantityLabel(value, unit)).toBe(want);
  });
});
