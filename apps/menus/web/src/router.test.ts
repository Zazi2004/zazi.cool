import { afterEach, describe, expect, it, vi } from "vitest";
import { matchRoute, navigate, setLeaveGuard, tabOf } from "./router";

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

describe("navigate with a leave guard", () => {
  function stubWindow() {
    const pushState = vi.fn();
    vi.stubGlobal("window", {
      location: { pathname: "/recipes/1/edit" },
      history: { pushState, replaceState: vi.fn() },
      dispatchEvent: vi.fn(),
    });
    return pushState;
  }

  afterEach(() => {
    setLeaveGuard(null);
    vi.unstubAllGlobals();
  });

  it("stays when the guard says so, and tells it where the user was going", () => {
    const pushState = stubWindow();
    const guard = vi.fn(() => false);
    setLeaveGuard(guard);
    navigate("/shopping");
    expect(guard).toHaveBeenCalledWith("/shopping");
    expect(pushState).not.toHaveBeenCalled();
  });

  it("leaves when the guard allows it, or when forced", () => {
    const pushState = stubWindow();
    setLeaveGuard(() => true);
    navigate("/shopping");
    setLeaveGuard(() => false);
    navigate("/ingredients", { force: true });
    expect(pushState.mock.calls.map((c) => c[2])).toEqual(["/shopping", "/ingredients"]);
  });
});
