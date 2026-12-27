import { describe, expect, it } from "vitest";

import type { SLAClock } from "./api/inbox";
import { ago, dueOf, nextClock, span } from "./time";

const now = Date.parse("2026-12-25T12:00:00Z");
const at = (minutes: number) => new Date(now + minutes * 60_000).toISOString();

function clock(changes: Partial<SLAClock>): SLAClock {
  return {
    target: "next_reply",
    due_at: at(30),
    warn_at: at(15),
    paused_at: null,
    stopped_at: null,
    ...changes,
  } as SLAClock;
}

describe("times", () => {
  it("words lengths in their largest unit", () => {
    expect([span(0), span(59 * 60_000), span(60 * 60_000), span(49 * 60 * 60_000)]).toEqual([
      "1 min",
      "59 min",
      "1 h",
      "2 d",
    ]);
    expect(ago(at(-0.5), now)).toBe("now");
    expect(ago(null, now)).toBe("");
  });
});

describe("dueOf", () => {
  it("is calm, then soon after the warning, then late", () => {
    expect(dueOf(clock({}), now)).toMatchObject({ short: "Due in 30 min", tone: "calm" });
    expect(dueOf(clock({ warn_at: at(-1) }), now)?.tone).toBe("soon");
    expect(dueOf(clock({ due_at: at(-90) }), now)).toMatchObject({ short: "Overdue by 1 h", tone: "late" });
  });

  it("says nothing of a paused or stopped clock", () => {
    expect(dueOf(clock({ paused_at: at(-1) }), now)).toBeNull();
    expect(dueOf(clock({ stopped_at: at(-1) }), now)).toBeNull();
  });
});

describe("nextClock", () => {
  it("picks the running clock that falls due first", () => {
    const first = clock({ due_at: at(5) });

    expect(nextClock([clock({}), clock({ due_at: at(1), paused_at: at(0) }), first])).toBe(first);
    expect(nextClock(undefined)).toBeNull();
  });
});
