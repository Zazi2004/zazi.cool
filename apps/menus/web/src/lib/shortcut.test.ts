import { describe, expect, it } from "vitest";
import golden from "../golden/shopping-list.json";
import { defaultShortcutName, frenchSpaces, shortcutName, shortcutSteps } from "./shortcut";

describe("shortcutName", () => {
  it.each([
    ["the golden list of the server", golden.shortcutUrl, "Courses zazi"],
    [
      "a name with spaces and accents",
      "shortcuts://run-shortcut?name=Liste%20de%20courses%20%C3%A9t%C3%A9&input=text&text=Sel",
      "Liste de courses été",
    ],
    [
      "a name with & and +",
      "shortcuts://run-shortcut?name=Sel%20%26%20poivre%20%2B&input=text&text=",
      "Sel & poivre +",
    ],
    ["no name", "shortcuts://run-shortcut?input=text&text=Sel", defaultShortcutName],
    ["a blank name", "shortcuts://run-shortcut?name=%20&input=text", defaultShortcutName],
    ["not a URL", "Courses zazi", defaultShortcutName],
  ])("reads %s", (_case, url, expected) => {
    expect(shortcutName(url)).toBe(expected);
  });
});

describe("shortcutSteps", () => {
  it("names the shortcut read from the URL", () => {
    expect(shortcutSteps("Liste été").join("\n")).toContain("«\u00a0Liste été\u00a0»");
  });

  it("never breaks a line inside guillemets or before a colon", () => {
    expect(frenchSpaces("Choisis « Texte » : ok ; fin")).toBe(
      "Choisis «\u00a0Texte\u00a0»\u00a0: ok\u00a0; fin",
    );
    for (const step of shortcutSteps("Courses zazi")) {
      expect(step).not.toMatch(/« | [»:;]/);
    }
  });
});
