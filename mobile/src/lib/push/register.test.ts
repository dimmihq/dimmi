import { beforeEach, expect, it, vi } from "vitest";

import { request } from "../api/client";
import { forgetAddresses, register } from "./register";

const vault = new Map<string, string>();
vi.mock("../vault", () => ({
  readVault: (key: string) => vault.get(key) ?? null,
  writeVault: (key: string, value: string | null) => (value === null ? vault.delete(key) : vault.set(key, value)),
}));
vi.mock("../api/client", () => ({ request: vi.fn() }));

const keys = { p256dh: "public", auth: "secret" };
const phone = { kind: "apple" as const, token: "abc", development: false };
const relay = vi.fn();

beforeEach(() => {
  vault.clear();
  let given = 0;
  relay.mockReset().mockImplementation(async () => {
    given += 1;
    return Response.json({ endpoint: `https://relay.test/push/v1/${given}` });
  });
  vi.stubGlobal("fetch", relay);
  vi.mocked(request)
    .mockReset()
    .mockImplementation(async (method) => (method === "GET" ? { phone_relay_url: "https://relay.test/" } : {}));
});

const endpoints = () =>
  vi
    .mocked(request)
    .mock.calls.filter(([method]) => method === "POST")
    .map(([, , body]) => (body as { endpoint: string }).endpoint);

it("keeps one address for as long as the phone's token holds", async () => {
  await register("notifications", phone, keys, "iPhone");
  await register("notifications", phone, keys, "iPhone");
  await register("notifications", { ...phone, token: "new" }, keys, "iPhone");

  expect(relay).toHaveBeenCalledTimes(2);
  expect(relay.mock.calls[0]?.[0]).toBe("https://relay.test/push/v1/phones");
  expect(endpoints()).toEqual([
    "https://relay.test/push/v1/1",
    "https://relay.test/push/v1/1",
    "https://relay.test/push/v1/2",
  ]);
});

it("takes a new address after signing out", async () => {
  await register("calls", phone, keys, "iPhone");
  forgetAddresses();
  await register("calls", phone, keys, "iPhone");

  expect(relay).toHaveBeenCalledTimes(2);
});

it("leaves a server from before the app alone", async () => {
  vi.mocked(request).mockResolvedValue({});
  await register("calls", phone, keys, "iPhone");

  expect(relay).not.toHaveBeenCalled();
  expect(endpoints()).toEqual([]);
});
