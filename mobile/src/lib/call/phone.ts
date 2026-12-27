/*
 * The phone's own call screen. A call rings there, locked or not, whether
 * a push or the open app hears of it first, and what the person does
 * there comes back here. The app's calls are named by the server's id;
 * the phone has its own, kept here.
 */
import {
  addCallAnsweredListener,
  addCallEndedListener,
  addCallSessionAddedListener,
  addSetMutedActionListener,
  type CallEndedReason,
  type CallSession,
  endCall,
  failIncomingCallConnected,
  fulfillIncomingCallConnected,
  getActiveCallSession,
  reportCallEnded,
  reportIncomingCall,
  setAudioSessionPortOverride,
  setMuted,
} from "expo-callkit-telecom";

import type { RingingCall } from "../api/calls";
import { native } from "../push/native";

/* rings is false in a simulator, where the app rings by itself. */
export const rings = native.rings;

export interface PhoneCall {
  call: RingingCall;
  workspace: string;
}

export interface PhoneEvents {
  rang: (ring: PhoneCall) => void;
  answered: (ring: PhoneCall) => void;
  /* ended is the person declining on the phone's screen, or hanging up. */
  ended: (ring: PhoneCall) => void;
  muted: (call: string, muted: boolean) => void;
}

interface Known {
  id: string;
  ring: PhoneCall;
  /* request is the answer the phone waits to hear the outcome of. */
  request?: string;
}

const known = new Map<string, Known>();

/*
 * over are the calls done with, for what the phone still says about them,
 * and when their last ring would have ended. A call nobody picked up can
 * ring here again later, and then ends later too.
 */
const over = new Map<string, number>();

const endOf = ({ call }: PhoneCall) => Date.parse(call.expires_at);

/*
 * payload is what a call's push carries.
 */
interface Payload {
  call_id: string;
  conversation_id: string;
  workspace_id: string;
  visitor?: string;
  expires_at: string;
}

function learn(session: CallSession | null): Known | null {
  const payload = session?.incomingCallEvent?.metadata as unknown as Payload | undefined;
  if (!session || !payload?.call_id) {
    return null;
  }
  const { call_id, conversation_id, workspace_id, visitor, expires_at } = payload;
  const found = known.get(call_id) ?? {
    id: session.id,
    ring: {
      call: { call_id, conversation_id, visitor: { name: visitor ?? "" }, expires_at },
      workspace: workspace_id,
    },
  };
  known.set(call_id, found);

  return found;
}

const byPhone = (id: string) => [...known.values()].find((one) => one.id === id) ?? null;

export function listenToPhone(events: PhoneEvents) {
  if (!rings) {
    return;
  }
  addCallSessionAddedListener(({ session }) => {
    const rang = learn(session);
    const last = rang && over.get(rang.ring.call.call_id);
    if (rang && last != null && endOf(rang.ring) <= last) {
      // Its push came late.
      phoneOver(rang.ring.call.call_id, "remoteEnded");
    } else if (rang) {
      over.delete(rang.ring.call.call_id);
      events.rang(rang.ring);
    }
  });
  addCallAnsweredListener(async ({ id, requestId }) => {
    // A push can ring before the app has started to listen.
    const answered = byPhone(id) ?? learn(await getActiveCallSession());
    if (answered) {
      answered.request = requestId;
      events.answered(answered.ring);
    } else {
      void failIncomingCallConnected(id, requestId);
    }
  });
  addCallEndedListener(({ session }) => {
    const ended = learn(session);
    const call = ended?.ring.call.call_id;
    if (ended && call) {
      known.delete(call);
      if (!over.has(call)) {
        over.set(call, endOf(ended.ring));
        events.ended(ended.ring);
      }
    }
  });
  addSetMutedActionListener(({ id, isMuted }) => {
    const call = byPhone(id)?.ring.call.call_id;
    if (call) {
      events.muted(call, isMuted);
    }
  });
}

/*
 * ringPhone rings for a call the open app heard of. One the phone rings
 * for already is refused, which is fine.
 */
export function ringPhone({ call, workspace }: PhoneCall) {
  const payload: Payload = {
    call_id: call.call_id,
    conversation_id: call.conversation_id,
    workspace_id: workspace,
    visitor: call.visitor.name,
    expires_at: call.expires_at,
  };
  void reportIncomingCall({
    eventId: call.call_id,
    serverCallId: call.call_id,
    caller: { id: call.conversation_id, displayName: call.visitor.name || "A visitor" },
    supportsHolding: false,
    supportsDTMF: false,
    metadata: { ...payload },
  }).catch(() => undefined);
}

export function phoneConnected(call: string) {
  const one = known.get(call);
  if (one?.request) {
    void fulfillIncomingCallConnected(one.request).catch(() => undefined);
    one.request = undefined;
  }
}

/*
 * PhoneEnding is why a call left the phone's screen: "here" when the
 * person hung up in the app.
 */
export type PhoneEnding = CallEndedReason | "here";

export function phoneOver(call: string, reason: PhoneEnding) {
  const one = known.get(call);
  // A call that ended before it rang here: whatever ring comes next is late.
  over.set(call, one ? endOf(one.ring) : (over.get(call) ?? Number.POSITIVE_INFINITY));
  if (!one) {
    return;
  }
  known.delete(call);
  if (one.request) {
    void failIncomingCallConnected(one.id, one.request).catch(() => undefined);
  }
  void (reason === "here" ? endCall(one.id) : reportCallEnded(one.id, reason)).catch(() => undefined);
}

export function phoneMuted(call: string, muted: boolean) {
  const one = known.get(call);
  if (one) {
    void setMuted(one.id, muted).catch(() => undefined);
  }
}

export function phoneSpeaker(on: boolean) {
  setAudioSessionPortOverride(on);
}
