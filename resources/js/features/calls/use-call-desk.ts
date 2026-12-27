/*
 * The person's side of voice calls: the ones ringing for them, announced on
 * their own channel, the callers waiting in the queue, and the one they are
 * on. Picking up opens the
 * microphone and the conversation the call is about. A call stops ringing
 * when somebody took it, the visitor left or its time ran out.
 */
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { useEffect, useRef, useState } from "react";

import { toast } from "@/components/base/toast/toast";
import { answerCall, declineCall, type RingingCall, type WaitingCall, waitingCallsQuery } from "@/lib/api/calls";
import { callerQuery } from "@/lib/api/workspace";
import type { Envelope } from "@/lib/realtime/bridge";
import { channels } from "@/lib/realtime/keys";
import { useChannel } from "@/lib/realtime/use-channel";

import { Line, type LineUpdate } from "../../../widget/lib/call/line";
import { ring } from "../../../widget/lib/call/ringing";

/*
 * AnsweredCall is what the desk needs to know of a call to take it.
 */
export type AnsweredCall = Pick<RingingCall, "call_id" | "conversation_id" | "visitor">;

export interface CurrentCall {
  call: AnsweredCall;
  state: LineUpdate["state"];
  muted: boolean;
  /* since is when the two were put through, in milliseconds. */
  since: number | null;
}

/*
 * troubles are the ways a call can go wrong that the person should hear
 * about; hanging up is not one of them.
 */
const troubles: Record<string, string> = {
  blocked: "Allow the microphone in your browser to take calls",
  call_taken: "Someone else took the call, or the caller left",
  lost: "The call dropped",
  failed: "The call could not be connected",
};

/*
 * useRinging keeps the calls ringing right now, oldest first.
 */
function useRinging(workspace: string) {
  const { data: caller } = useQuery(callerQuery(workspace));
  const [calls, setCalls] = useState<RingingCall[]>([]);
  const drop = (id: string) => setCalls((before) => before.filter((call) => call.call_id !== id));
  const member = caller?.member?.id;
  useChannel(member ? channels.member(member) : null, {
    onEnvelope: ({ event, data }: Envelope) => {
      if (event === "call.ringing") {
        const call = data as RingingCall;
        setCalls((before) => [...before.filter((other) => other.call_id !== call.call_id), call]);
      } else if (event === "call.stopped") {
        drop((data as { call_id: string }).call_id);
      }
    },
  });

  const first = calls[0];
  useEffect(() => {
    if (!first) {
      return;
    }
    const left = Math.max(0, Date.parse(first.expires_at) - Date.now());
    const timer = setTimeout(
      () => setCalls((before) => before.filter((call) => call.call_id !== first.call_id)),
      left + 1000,
    );
    return () => clearTimeout(timer);
  }, [first]);

  return { first, drop };
}

/*
 * useWaiting keeps the callers in the queue. The workspace's channel says
 * when they changed, and coming back after a lost connection asks again.
 */
function useWaiting(workspace: string): WaitingCall[] {
  const client = useQueryClient();
  const query = waitingCallsQuery(workspace);
  const { data } = useQuery(query);
  const refresh = () => void client.invalidateQueries({ queryKey: query.queryKey });
  useChannel(channels.workspace(workspace), {
    onEnvelope: ({ event }: Envelope) => {
      if (event === "call.queue") {
        refresh();
      }
    },
    onSubscribed: (_, wasRecovering) => {
      if (wasRecovering) {
        refresh();
      }
    },
  });

  return data ?? [];
}

/*
 * useRingtone rings while there is a call to pick up. A browser keeps it
 * silent until the person has clicked something on the page.
 */
function useRingtone(on: boolean) {
  useEffect(() => {
    if (!on) {
      return;
    }
    const context = new AudioContext();
    const stop = ring(context, 0.12);
    return () => {
      stop();
      void context.close();
    };
  }, [on]);
}

export function useCallDesk(workspace: string) {
  const navigate = useNavigate();
  const { first, drop } = useRinging(workspace);
  const waiting = useWaiting(workspace);
  const [current, setCurrent] = useState<CurrentCall | null>(null);
  const line = useRef<Line | null>(null);
  useRingtone(Boolean(first) && !current);
  useEffect(() => () => line.current?.hangUp(), []);

  const update = (call: AnsweredCall, { state, reason }: LineUpdate) => {
    if (state !== "ended") {
      const since = state === "teammate" ? Date.now() : null;
      setCurrent((before) => ({ call, state, muted: before?.muted ?? false, since: before?.since ?? since }));
      return;
    }
    line.current = null;
    setCurrent(null);
    if (reason && troubles[reason]) {
      toast.error(troubles[reason]);
    }
  };

  const answer = (call: AnsweredCall) => {
    line.current = new Line({
      offers: false,
      ticket: () => answerCall(workspace, call.call_id),
      update: (change) => update(call, change),
    });
    setCurrent({ call, state: "connecting", muted: false, since: null });
    drop(call.call_id);
    void line.current.start();
    void navigate({
      to: "/d/inbox/$view/$conversation",
      params: { view: "all", conversation: call.conversation_id },
    });
  };

  return {
    ringing: current ? undefined : first,
    waiting: waiting.filter((call) => call.id !== first?.call_id && call.id !== current?.call.call_id),
    current,
    answer,
    pick: ({ id, conversation_id, visitor }: WaitingCall) =>
      answer({ call_id: id, conversation_id, visitor: { name: visitor ?? "" } }),
    decline: (call: RingingCall) => {
      drop(call.call_id);
      void declineCall(workspace, call.call_id).catch(() => undefined);
    },
    mute: () =>
      setCurrent((before) => {
        if (!before) {
          return null;
        }
        line.current?.mute(!before.muted);
        return { ...before, muted: !before.muted };
      }),
    hangUp: () => line.current?.hangUp(),
    level: () => line.current?.level().them ?? 0,
  };
}
