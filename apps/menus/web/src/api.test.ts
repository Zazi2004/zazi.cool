import { afterEach, describe, expect, it, vi } from "vitest";
import {
  ApiError,
  createIngredient,
  deleteRecipe,
  getRecipe,
  hasSession,
  login,
  updateRecipe,
} from "./api";

function stubFetch(response: Response | Error) {
  const fetchMock = vi.fn(async () => {
    if (response instanceof Error) throw response;
    return response;
  });
  vi.stubGlobal("fetch", fetchMock);
  return fetchMock;
}

afterEach(() => vi.unstubAllGlobals());

describe("hasSession", () => {
  it("is true with a session", async () => {
    stubFetch(Response.json({ authenticated: true }));
    expect(await hasSession()).toBe(true);
  });

  it("is false on 401", async () => {
    stubFetch(Response.json({ error: "unauthorized" }, { status: 401 }));
    expect(await hasSession()).toBe(false);
  });

  it("throws on other failures", async () => {
    stubFetch(new Response("boom", { status: 500 }));
    await expect(hasSession()).rejects.toMatchObject({ status: 500 });
  });
});

describe("login", () => {
  it("posts the password as JSON", async () => {
    const fetchMock = stubFetch(new Response(null, { status: 204 }));
    await login("secret");
    const [path, init] = fetchMock.mock.calls[0] as unknown as [string, RequestInit];
    expect(path).toBe("/api/login");
    expect(init.method).toBe("POST");
    expect(new Headers(init.headers).get("Content-Type")).toBe("application/json");
    expect(init.body).toBe(JSON.stringify({ password: "secret" }));
  });

  it("exposes the server message on a wrong password", async () => {
    stubFetch(
      Response.json({ error: "bad_password", message: "Mot de passe incorrect." }, { status: 401 }),
    );
    const err = await login("nope").catch((e: unknown) => e);
    expect(err).toBeInstanceOf(ApiError);
    expect(err).toMatchObject({
      status: 401,
      code: "bad_password",
      message: "Mot de passe incorrect.",
    });
  });

  it("reports a network failure", async () => {
    stubFetch(new TypeError("Failed to fetch"));
    await expect(login("x")).rejects.toMatchObject({ status: 0, code: "network" });
  });
});

describe("getRecipe", () => {
  it("asks for the stored recipe without servings", async () => {
    const fetchMock = stubFetch(Response.json({ id: 3 }));
    await getRecipe(3);
    expect((fetchMock.mock.calls[0] as unknown as [string])[0]).toBe("/api/recipes/3");
  });

  it("asks the server to scale the quantities (NF2)", async () => {
    const fetchMock = stubFetch(Response.json({ id: 3 }));
    await getRecipe(3, 6);
    expect((fetchMock.mock.calls[0] as unknown as [string])[0]).toBe("/api/recipes/3?servings=6");
  });

  it("throws 404 for an unknown recipe", async () => {
    stubFetch(
      Response.json(
        { error: "not_found", message: "Cette recette n'existe pas." },
        { status: 404 },
      ),
    );
    await expect(getRecipe(9)).rejects.toMatchObject({ status: 404, code: "not_found" });
  });
});

describe("deleteRecipe", () => {
  it("sends DELETE and accepts 204", async () => {
    const fetchMock = stubFetch(new Response(null, { status: 204 }));
    await deleteRecipe(3);
    const [path, init] = fetchMock.mock.calls[0] as unknown as [string, RequestInit];
    expect(path).toBe("/api/recipes/3");
    expect(init.method).toBe("DELETE");
  });
});

describe("createIngredient", () => {
  it("returns the created ingredient, not in the pantry", async () => {
    const created = { id: 7, name: "lait de coco", pantry: false, usedBy: 0 };
    const fetchMock = stubFetch(Response.json(created, { status: 201 }));
    expect(await createIngredient("lait de coco")).toEqual(created);
    const [, init] = fetchMock.mock.calls[0] as unknown as [string, RequestInit];
    expect(init.body).toBe(JSON.stringify({ name: "lait de coco", pantry: false }));
  });

  // CA6: creating « Oignon » while « oignon » exists selects the existing one.
  it("CA6: returns the existing ingredient on 409", async () => {
    const existing = { id: 2, name: "oignon", pantry: false, usedBy: 3 };
    stubFetch(
      Response.json(
        {
          error: "ingredient_exists",
          message: "Cet ingrédient existe déjà.",
          ingredient: existing,
        },
        { status: 409 },
      ),
    );
    expect(await createIngredient("Oignon")).toEqual(existing);
  });

  it("throws the other errors", async () => {
    stubFetch(
      Response.json({ error: "invalid_ingredient", message: "Nom trop long." }, { status: 422 }),
    );
    await expect(createIngredient("x")).rejects.toMatchObject({
      status: 422,
      message: "Nom trop long.",
    });
  });
});

describe("updateRecipe", () => {
  it("sends the whole recipe with PUT", async () => {
    const fetchMock = stubFetch(Response.json({ id: 3 }));
    const input = {
      title: "Curry",
      servings: 4,
      tags: [],
      photoId: null,
      ingredients: [],
      steps: [],
      macros: { kcal: null, protein: null, carbs: null, fat: null },
    };
    await updateRecipe(3, input);
    const [path, init] = fetchMock.mock.calls[0] as unknown as [string, RequestInit];
    expect(path).toBe("/api/recipes/3");
    expect(init.method).toBe("PUT");
    expect(init.body).toBe(JSON.stringify(input));
  });
});
