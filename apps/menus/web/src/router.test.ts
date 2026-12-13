import { describe, expect, it } from "vitest";
import { matchRoute, tabOf } from "./router";

describe("matchRoute", () => {
  it.each([
    ["/", { name: "recipes" }],
    ["/recipes/new", { name: "recipeNew" }],
    ["/recipes/12", { name: "recipe", id: 12 }],
    ["/recipes/12/", { name: "recipe", id: 12 }],
    ["/recipes/12/edit", { name: "recipeEdit", id: 12 }],
    ["/shopping", { name: "shopping" }],
    ["/shopping/", { name: "shopping" }],
    ["/ingredients", { name: "ingredients" }],
    ["/login", { name: "login" }],
  ])("%s", (path, want) => {
    expect(matchRoute(path)).toEqual(want);
  });

  it.each([
    "/recipes",
    "/recipes/0",
    "/recipes/abc",
    "/recipes/-1",
    "/recipes/new/edit",
    "/recipes/1/delete",
    "/recipes/1/edit/2",
    "/shopping/1",
    "/nope",
  ])("%s is not found", (path) => {
    expect(matchRoute(path)).toEqual({ name: "notFound" });
  });
});

describe("tabOf", () => {
  it.each([
    ["/", "recipes"],
    ["/recipes/new", "recipes"],
    ["/recipes/3", "recipes"],
    ["/recipes/3/edit", "recipes"],
    ["/shopping", "shopping"],
    ["/ingredients", "ingredients"],
    ["/login", null],
    ["/nope", null],
  ])("%s → %s", (path, want) => {
    expect(tabOf(matchRoute(path))).toBe(want);
  });
});
