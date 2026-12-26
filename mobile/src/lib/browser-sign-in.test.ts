import { describe, expect, it, vi } from "vitest";

vi.mock("expo-crypto", () => ({}));
vi.mock("expo-web-browser", () => ({}));
vi.mock("./api/auth", () => ({}));
vi.mock("./api/client", () => ({}));
vi.mock("./session", () => ({}));

import { browserAddress } from "./browser-sign-in";

const after = encodeURIComponent("/login/app?challenge=c&state=s");

describe("browserAddress", () => {
  it("comes back to the app's page once signed in", () => {
    expect(browserAddress("https://d.co", "/auth/google/redirect", "c", "s")).toBe(
      `https://d.co/auth/google/redirect?redirect=${after}`,
    );
  });

  it("keeps the query and the host of a full address", () => {
    expect(browserAddress("https://d.co", "https://d.co/sso?id=1", "c", "s")).toBe(
      `https://d.co/sso?id=1&redirect=${after}`,
    );
  });
});
