import { describe, expect, it } from "vitest";

import { callText } from "./conversations";

const actor = { type: "member", id: "mem_1", name: "Maya" };

describe("callText", () => {
  it("says who picked up", () => {
    expect(callText({ name: "call.answered", actor })).toBe("Maya picked up the call");
  });

  it("says how long the call ran, and when nobody picked up", () => {
    expect(callText({ name: "call.ended", actor, reason: "visitor", duration_seconds: 125 })).toBe(
      "Call ended after 2:05",
    );
    expect(callText({ name: "call.ended", actor, reason: "unanswered", duration_seconds: 9 })).toBe(
      "Call ended after 0:09. Nobody picked up",
    );
  });
});
