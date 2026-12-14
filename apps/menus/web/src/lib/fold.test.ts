import { describe, expect, it } from "vitest";
import foldGolden from "../golden/fold.json";
import { fold } from "./fold";

// golden/fold.json is written by the Go tests from recipe.Key: the search of the front
// must give the same key as the server for every case.
describe("fold matches recipe.Key", () => {
  it.each(foldGolden.map((c) => [c.input, c.key]))("%j → %j", (input, key) => {
    expect(fold(input)).toBe(key);
  });
});
