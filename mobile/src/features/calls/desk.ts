/*
 * The calls ringing for the person and the one they are on. A call stops
 * ringing when somebody took it, the customer left or its time ran out.
 */
import { answerCall, declineCall, type RingingCall } from "@/lib/api/calls";
import { Line, type LineUpdate } from "@/lib/call/line";
import { loudspeaker } from "@/lib/call/sound";
import type { Envelope } from "@/lib/realtime";
import { Store } from "@/lib/store";
import { showToast } from "@/lib/toast";

export interface CurrentCall {
  call: RingingCall;
  workspace: string;
  muted: boolean;
  speaker: boolean;
  /* small is true while the person uses the rest of the app. */
  small: boolean;
  /* since is when the two could hear each other, in milliseconds. */
  since: number | null;
}

export interface Desk {
  ringing: RingingCall[];
  current: CurrentCall | null;
}

export const desk = new Store<Desk>({ ringing: [], current: null });

/*
 * troubles are the ways a call can go wrong that the person should hear
 * about; hanging up is not one of them.
 */
const troubles: Record<string, string> = {
  blocked: "Allow the microphone for dimmi in your phone’s settings to take calls.",
  call_taken: "The call is no longer ringing.",
  unreachable: "Can’t reach the server. The call wasn’t picked up.",
  lost: "The call dropped.",
  failed: "The call could not be connected.",
};

let line: Line | null = null;

function change(changes: Partial<CurrentCall>) {
  const { current } = desk.get();
  if (current) {
    desk.set({ ...desk.get(), current: { ...current, ...changes } });
  }
}

export function stopRinging(id: string) {
  desk.set({ ...desk.get(), ringing: desk.get().ringing.filter((call) => call.call_id !== id) });
}

/*
 * hearCalls takes in what the server tells the person about calls.
 */
export function hearCalls({ event, data }: Envelope) {
  if (event === "call.ringing") {
    const call = data as RingingCall;
    stopRinging(call.call_id);
    desk.set({ ...desk.get(), ringing: [...desk.get().ringing, call] });
  } else if (event === "call.stopped") {
    stopRinging((data as { call_id: string }).call_id);
  }
}

function update({ state, reason }: LineUpdate) {
  if (state === "talking") {
    change({ since: desk.get().current?.since ?? Date.now() });
  }
  if (state === "ended") {
    line = null;
    desk.set({ ...desk.get(), current: null });
    const trouble = troubles[reason ?? ""];
    if (trouble) {
      showToast(trouble);
    }
  }
}

export function pickUp(workspace: string, call: RingingCall) {
  if (desk.get().current) {
    return;
  }
  stopRinging(call.call_id);
  desk.set({
    ...desk.get(),
    current: { call, workspace, muted: false, speaker: false, small: false, since: null },
  });
  line = new Line({ ticket: () => answerCall(workspace, call.call_id), update });
  void line.start();
}

export function decline(workspace: string, call: RingingCall) {
  stopRinging(call.call_id);
  void declineCall(workspace, call.call_id).catch(() => undefined);
}

export function mute(muted: boolean) {
  line?.mute(muted);
  change({ muted });
}

export function speaker(on: boolean) {
  change({ speaker: on });
  void loudspeaker(on).catch(() => change({ speaker: !on }));
}

export function shrink(small: boolean) {
  change({ small });
}

export function hangUp() {
  line?.hangUp();
}

/*
 * leaveCalls ends everything when the person leaves the workspace.
 */
export function leaveCalls() {
  hangUp();
  desk.set({ ...desk.get(), ringing: [] });
}
