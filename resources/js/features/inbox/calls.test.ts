import { describe, expect, it } from "vitest";

import { callText } from "./conversations";

const actor = { type: "member", id: "mem_1", name: "Maya" };

describe("callText", () => {
  it("says who called", () => {
    const customer = { type: "contact", id: "ctc_1", name: "Ada" };
    expect(callText({ name: "call.started", actor: customer })).toBe("Ada started a call");
    expect(callText({ name: "call.started", actor: { ...customer, name: "" } })).toBe("The customer started a call");
  });

  it("says when the customer left before anybody picked up, and how long they waited", () => {
    expect(
      callText({
        name: "call.ended",
        actor,
        reason: "visitor",
        duration_seconds: 80,
        waited_seconds: 65,
        missed: true,
      }),
    ).toBe("Call ended after 1:20. Waited 1:05. Nobody picked up");
  });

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
