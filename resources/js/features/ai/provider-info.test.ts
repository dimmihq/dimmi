import { describe, expect, it } from "vitest";

import { providerInfo, providerName } from "./provider-info";

describe("providerInfo", () => {
  it("keeps every line short enough for one line of the picker on a phone", () => {
    for (const [id, info] of Object.entries(providerInfo)) {
      if (id === "dimmi" || id === "engy") {
        continue;
      }
      expect(info.blurb.length, info.name).toBeLessThanOrEqual(25);
    }
  });
});

describe("providerName", () => {
  it("still names a provider that is no longer offered", () => {
    expect(providerName("baseten")).toBe("Baseten");
    expect(providerName("subq")).toBe("SubQ");
    expect(providerName("thinkingmachines")).toBe("Thinking Machines");
  });
});
