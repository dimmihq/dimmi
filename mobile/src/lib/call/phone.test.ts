import { beforeEach, expect, it, vi } from "vitest";

const heard: Record<string, (event: unknown) => unknown> = {};
const library = vi.hoisted(() => ({
  endCall: vi.fn(async () => undefined),
  failIncomingCallConnected: vi.fn(async () => undefined),
  fulfillIncomingCallConnected: vi.fn(async () => undefined),
  getActiveCallSession: vi.fn(async (): Promise<unknown> => null),
  reportCallEnded: vi.fn(async () => undefined),
  reportIncomingCall: vi.fn(async () => undefined),
  setMuted: vi.fn(async () => undefined),
}));
vi.mock("../push/native", () => ({ native: { rings: true } }));
vi.mock("expo-callkit-telecom", () => ({
  ...library,
  addCallAnsweredListener: (listener: () => void) => (heard.answered = listener),
  addCallEndedListener: (listener: () => void) => (heard.ended = listener),
  addCallSessionAddedListener: (listener: () => void) => (heard.added = listener),
  addSetMutedActionListener: (listener: () => void) => (heard.muted = listener),
}));

import { listenToPhone, phoneConnected, phoneOver } from "./phone";

const events = { rang: vi.fn(), answered: vi.fn(), ended: vi.fn(), muted: vi.fn() };
listenToPhone(events);

let number = 0;
let session: { id: string; incomingCallEvent: { metadata: Record<string, string> } };
beforeEach(() => {
  vi.clearAllMocks();
  number += 1;
  session = {
    id: `phone-${number}`,
    incomingCallEvent: {
      metadata: {
        call_id: `call-${number}`,
        conversation_id: "conv_1",
        workspace_id: "ws_1",
        visitor: "Ada",
        expires_at: "2026-12-25T20:00:00Z",
      },
    },
  };
});

const ring = () => ({
  workspace: "ws_1",
  call: {
    call_id: `call-${number}`,
    conversation_id: "conv_1",
    visitor: { name: "Ada" },
    expires_at: "2026-12-25T20:00:00Z",
  },
});

it("answers a call that rang before the app was there, and says when they talk", async () => {
  library.getActiveCallSession.mockResolvedValue(session);
  await heard.answered?.({ id: session.id, requestId: "r1" });
  expect(events.answered).toHaveBeenCalledWith(ring());

  phoneConnected(`call-${number}`);
  expect(library.fulfillIncomingCallConnected).toHaveBeenCalledWith("r1");
});

it("tells a decline once", () => {
  heard.added?.({ session });
  heard.ended?.({ session });
  heard.ended?.({ session });
  expect(events.ended).toHaveBeenCalledExactlyOnceWith(ring());
});

it("takes hanging up in the app off the phone, without hearing it as a decline", () => {
  heard.added?.({ session });
  phoneOver(`call-${number}`, "here");
  expect(library.endCall).toHaveBeenCalledWith(session.id);
  heard.ended?.({ session });
  expect(events.ended).not.toHaveBeenCalled();
});

it("stops a push that comes after somebody else picked up", () => {
  phoneOver(`call-${number}`, "answeredElsewhere");
  heard.added?.({ session });
  expect(events.rang).not.toHaveBeenCalled();
  expect(library.reportCallEnded).toHaveBeenCalledWith(session.id, "remoteEnded");
});

it("rings again when the same call comes back to the person", () => {
  heard.added?.({ session });
  phoneOver(`call-${number}`, "answeredElsewhere");
  heard.ended?.({ session });
  phoneOver(`call-${number}`, "answeredElsewhere");
  heard.added?.({ session });
  expect(events.rang).toHaveBeenCalledOnce();

  session.incomingCallEvent.metadata.expires_at = "2026-12-25T20:01:00Z";
  heard.added?.({ session });
  expect(events.rang).toHaveBeenCalledTimes(2);
  heard.ended?.({ session });
  expect(events.ended).toHaveBeenCalledOnce();
});
