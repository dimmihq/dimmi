import { describe, expect, it } from "vitest";

import type { AiProviderKey } from "@/lib/api/ai";

import { clipKeys, dollars } from "./clip-keys";

const key = (id: string, provider: string, status: string) => ({ id, provider, status }) as AiProviderKey;

describe("clipKeys", () => {
  it("keeps the keys that make clips, working ones first and Meta's before OpenRouter's", () => {
    const keys = [
      key("a", "openai", "valid"),
      key("b", "meta", "error"),
      key("c", "openrouter", "valid"),
      key("d", "meta", "valid"),
    ];

    expect(clipKeys(keys).map((each) => each.id)).toEqual(["d", "c", "b"]);
  });
});

describe("dollars", () => {
  it("writes cents in full", () => {
    expect(dollars(0.5)).toBe("$0.50");
  });
});
