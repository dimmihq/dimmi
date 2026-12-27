import { describe, expect, it } from "vitest";

import { readServer, serverName } from "./server-address";

describe("readServer", () => {
  it.each([
    ["support.acme.com", "https://support.acme.com"],
    ["https://Support.acme.com/login?x=1", "https://support.acme.com"],
    ["localhost:8080", "http://localhost:8080"],
    ["http://192.168.1.20:8080", "http://192.168.1.20:8080"],
  ])("reads %s", (typed, server) => {
    expect(readServer(typed)).toBe(server);
  });

  it.each(["", "acme", "http://support.acme.com", "ftp://acme.com", "you@evil.com", "http://10.evil.com"])(
    "refuses %s",
    (typed) => {
      expect(readServer(typed)).toBeNull();
    },
  );

  it("shows a server by its host", () => {
    expect(serverName("https://support.acme.com")).toBe("support.acme.com");
  });
});
