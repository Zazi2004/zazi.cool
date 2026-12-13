import { describe, expect, it } from "vitest";
import { ApiError } from "../api";
import { badPasswordMessage, blockedMessage, loginError } from "./loginError";

describe("loginError", () => {
  it("401 is a wrong password", () => {
    expect(loginError(new ApiError(401, "bad_password", "x"))).toEqual({
      message: badPasswordMessage,
      blocked: false,
    });
  });

  it("429 blocks the button", () => {
    expect(loginError(new ApiError(429, "too_many_attempts", "x"))).toEqual({
      message: blockedMessage,
      blocked: true,
    });
  });

  it("other API errors show the server message", () => {
    expect(loginError(new ApiError(0, "network", "Impossible de joindre le serveur."))).toEqual({
      message: "Impossible de joindre le serveur.",
      blocked: false,
    });
  });

  it("anything else gets a generic message", () => {
    expect(loginError(new Error("boom")).blocked).toBe(false);
  });
});
