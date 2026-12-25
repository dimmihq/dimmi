import { describe, expect, it } from "vitest";

import { ApiError } from "@/lib/api/client";

import { checkProduct, productBody, productLook, productRefusal, productValues } from "./product-values";

const values = (change = {}) => ({ ...productValues(), name: "Orbit", address: "https://app.example.com", ...change });

describe("product values", () => {
  it("starts with changes off", () => {
    expect(productValues().allowChanges).toBe(false);
  });

  it("asks for a name, a full address and the account's password", () => {
    expect(checkProduct(productValues(), false)).toEqual({
      name: "Give the product a name.",
      address: "Enter the full address, starting with https://.",
    });
    expect(checkProduct(values({ username: "maya" }), false).password).toBeDefined();
    expect(checkProduct(values({ username: "maya" }), true)).toEqual({});
    expect(checkProduct(values(), false)).toEqual({});
  });

  it("never sends an empty password, which would clear the stored one", () => {
    const body = productBody(values({ hosts: "login.example.com, cdn.example.com", allowChanges: true }));

    expect(body).not.toHaveProperty("password");
    expect(body).not.toHaveProperty("authenticator_key");
    expect(body.hosts).toEqual(["login.example.com", "cdn.example.com"]);
    expect(body.allow_changes).toBe(true);
    expect(productBody(values({ password: " a b " })).password).toBe(" a b ");
  });

  it("says how the last sign-in went", () => {
    const at = "2026-12-25T09:00:00Z";
    expect(productLook({ last_error: "Wrong password", signed_in_at: at, username: "maya" }).tone).toBe("rose");
    expect(productLook({ last_error: null, signed_in_at: at, username: "maya" }).label).toBe("Signed in");
    expect(productLook({ last_error: null, signed_in_at: null, username: "maya" }).label).toBe("Not tested");
    expect(productLook({ last_error: null, signed_in_at: null, username: null }).label).toBe("No sign-in");
  });

  it("places a refusal beside its field, or above the buttons", () => {
    const refused = new ApiError(422, "product_password_required", "Enter it again.", { password: "Enter it again." });
    expect(productRefusal(refused)).toEqual({ password: "Enter it again." });
    expect(productRefusal(new ApiError(409, "limit", "Too many.")).form).toBe("Too many.");
    expect(productRefusal(new Error("offline")).form).toContain("could not reach");
  });
});
