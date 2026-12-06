import { describe, expect, it } from "vitest";

import type { Integration, SlackRoom } from "@/lib/api/integrations";

import { draftOf, integrationHealth, landingOf, roomChange, roomLine } from "./integrations";

const room: SlackRoom = {
  id: "chr_1",
  object: "channel_room",
  channel_id: "chn_1",
  external_id: "C1",
  name: "#acme-support",
  status: "active",
  mode: "shared",
  trigger: "author_window",
  is_shared_external: true,
  settings: { agent_mode: "draft" },
  last_error: null,
  removed_at: null,
};

describe("roomChange", () => {
  it("sends nothing when nothing changed", () => {
    expect(roomChange(room, draftOf(room))).toBeNull();
  });

  it("sends only what changed and clears settings put back to their default", () => {
    const draft = { ...draftOf(room), agent_mode: "auto" as const, auto_reply_after_seconds: 300 };

    expect(roomChange(room, draft)).toEqual({
      settings: { agent_mode: null, auto_reply_after_seconds: 300 },
    });
  });

  it("sends the reply's own words, and clears it when emptied", () => {
    const own = { ...room, settings: { auto_reply_after_seconds: 60, auto_reply_message: "Seen it." } };

    expect(roomChange(room, { ...draftOf(room), auto_reply_message: "Seen it." })).toEqual({
      settings: { auto_reply_message: "Seen it." },
    });
    expect(roomChange(own, { ...draftOf(own), auto_reply_message: "  " })).toEqual({
      settings: { auto_reply_message: null },
    });
  });

  it("sends the mode alone when the room becomes team only", () => {
    expect(roomChange(room, { ...draftOf(room), mode: "internal" as const })).toEqual({ mode: "internal" });
  });
});

describe("landingOf", () => {
  it("reads a connected installation or a declined one", () => {
    expect(landingOf("?connected=itg_1")).toEqual({ kind: "connected", id: "itg_1" });
    expect(landingOf("?error=denied")).toEqual({
      kind: "error",
      message: "The connection was declined, so nothing changed.",
    });
    expect(landingOf("?error=strange")?.kind).toBe("error");
    expect(landingOf("")).toBeNull();
  });
});

describe("integrationHealth", () => {
  const base = { status: "active", features: [] } as unknown as Integration;

  it("tells working, missing permissions and broken apart", () => {
    expect(integrationHealth(base)).toBe("connected");
    expect(
      integrationHealth({
        ...base,
        features: [{ name: "operator", status: "blocked_missing_scope", missing_scopes: ["im:history"] }],
      }),
    ).toBe("needs_permissions");
    expect(integrationHealth({ ...base, status: "error" })).toBe("broken");
  });
});

describe("roomLine", () => {
  it("says who the customer is and what the agent does, or asks for the app back", () => {
    expect(roomLine(room)).toBe("Shared with a customer · Draft for review");
    expect(roomLine({ ...room, mode: "internal" })).toBe("Team only");
    expect(roomLine({ ...room, status: "removed" })).toContain("Invite @dimmi to the channel again");
  });
});
