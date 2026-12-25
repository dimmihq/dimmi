import { describe, expect, it } from "vitest";

import type { AiFeature, AiProviderDescriptor, AiProviderKey } from "@/lib/api/ai";
import { coverageLine, turnsOn } from "./features";

function descriptor(id: string, features: AiFeature[]): AiProviderDescriptor {
  return { id, name: id, auth_type: "api_key", key_required: true, docs_url: "", available: true, features };
}

const providers = [
  descriptor("openai", ["answers", "search", "images"]),
  descriptor("openrouter", ["answers", "search", "images", "video"]),
  descriptor("google", ["answers", "search"]),
  descriptor("meta", ["answers", "images", "video"]),
  descriptor("openai_compatible", ["answers", "search"]),
];

describe("turnsOn", () => {
  it("says what a key turns on in a sentence", () => {
    expect(turnsOn(descriptor("anthropic", ["answers"]))).toBe("Turns on answers.");
    expect(turnsOn(descriptor("openai", ["answers", "search"]))).toBe("Turns on answers and smart search.");
    expect(turnsOn(descriptor("meta", ["answers", "images", "video"]))).toBe(
      "Turns on answers, pictures, and video clips.",
    );
  });
});

describe("coverageLine", () => {
  const keys = [{ id: "aik_1", name: "My router", provider: "openrouter" } as AiProviderKey];

  it("names the workspace's key that does the work", () => {
    expect(coverageLine({ feature: "video", on: true, key_id: "aik_1" }, keys, providers)).toBe(
      "Makes clips of a presenter · on your My router key",
    );
  });

  it("says when the built-in models do it", () => {
    expect(coverageLine({ feature: "answers", on: true, key_id: null }, keys, providers)).toBe(
      "Your agents and Operator write replies · included with dimmi",
    );
  });

  it("names the keys that would turn a feature on", () => {
    expect(coverageLine({ feature: "video", on: false, key_id: null }, [], providers)).toBe(
      "Needs a key from OpenRouter or Meta Muse.",
    );
    expect(coverageLine({ feature: "search", on: false, key_id: null }, [], providers)).toBe(
      "Needs a key from OpenAI, OpenRouter, or Google Gemini.",
    );
  });
});
