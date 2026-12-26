import { describe, expect, it } from "vitest";

import { eventText } from "./words";

const event = (name: string, actor: string, more = {}) => ({ name, actor: { type: "contact", name: actor }, ...more });

describe("a call in the thread", () => {
  it("says who called, who picked up and how long it ran", () => {
    expect(eventText(event("call.started", "Ada"))).toBe("Ada started a call");
    expect(eventText(event("call.started", ""))).toBe("The customer started a call");
    expect(eventText(event("call.answered", "Maya"))).toBe("Maya picked up the call");
    expect(eventText(event("call.ended", "", { duration_seconds: 125 }))).toBe("Call ended after 2:05");
  });

  it("says when nobody picked up", () => {
    const missed = { duration_seconds: 80, waited_seconds: 65, missed: true };
    expect(eventText(event("call.ended", "", missed))).toBe("Call ended after 1:20. Waited 1:05. Nobody picked up");
  });
});
