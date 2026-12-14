import { describe, expect, it } from "vitest";
import { APLAT, aplatColor, initialOf } from "./aplatColor";

describe("aplatColor", () => {
  it("is deterministic", () => {
    expect(aplatColor("Riz cantonais")).toBe(aplatColor("Riz cantonais"));
  });

  it("always picks a color of the palette", () => {
    const titles = [
      "",
      "a",
      "Crème brûlée",
      "Œufs mimosa",
      "Chili sin carne",
      "🍕 Pizza",
      "x".repeat(120),
    ];
    for (const title of titles) expect(APLAT).toContain(aplatColor(title));
  });

  it("gives the colors of the mock-ups", () => {
    // recettes-clair.html: the same titles, the same colors.
    expect(aplatColor("Curry de lentilles corail")).toBe("#B0306A");
    expect(aplatColor("Riz cantonais")).toBe("#3A4FA0");
    expect(aplatColor("Gratin dauphinois")).toBe("#C24A12");
    expect(aplatColor("Crème brûlée")).toBe("#2F6FB0");
    expect(aplatColor("Quiche lorraine")).toBe("#1F7A5A");
  });

  it("spreads titles over several colors", () => {
    const titles = ["Curry", "Riz", "Gratin", "Poulet", "Crème", "Salade", "Soupe", "Quiche"];
    expect(new Set(titles.map(aplatColor)).size).toBeGreaterThan(3);
  });
});

describe("initialOf", () => {
  it.each([
    ["curry de lentilles", "C"],
    ["  riz", "R"],
    ["échalotes confites", "É"],
    ["œufs mimosa", "Œ"],
    ["", ""],
  ])("%j → %j", (title, initial) => {
    expect(initialOf(title)).toBe(initial);
  });
});
