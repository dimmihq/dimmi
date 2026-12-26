/*
 * The lines about voice calls in a thread: what the server says happened
 * on them, put between the messages. It loads with the thread chunk.
 */
import type { Http } from "../client/http";
import type { Message as ApiMessage } from "../client/store";
import type { CallLine, Message } from "../content";
import { when } from "./map";

/*
 * CallEvent is one thing that happened on a voice call of a conversation.
 */
interface CallEvent {
  id: string;
  name: string;
  teammate: { name: string | null } | null;
  duration_seconds: number | null;
  waited_seconds?: number | null;
  missed: boolean;
  created_at: string;
}

const known = new Map<string, CallEvent[]>();

/*
 * readCalls reads what happened on the conversation's calls and reports
 * whether there is anything to show. Without an answer the thread shows
 * its messages and what it knew before.
 */
export async function readCalls(http: Http, conversation: string): Promise<boolean> {
  try {
    const res = await http.get<{ data: CallEvent[] }>(`/conversations/${conversation}/call-events`);
    known.set(conversation, res.data);
    return res.data.length > 0;
  } catch {
    return false;
  }
}

const steps: Record<string, CallLine["step"]> = {
  "call.started": "started",
  "call.answered": "answered",
  "call.ended": "ended",
};

function toLine(call: CallEvent, now: number): Message[] {
  const step = steps[call.name];
  if (!step) {
    return [];
  }

  return [
    {
      from: "call",
      id: call.id,
      key: call.id,
      at: when(call.created_at, now),
      ...(call.teammate?.name ? { author: call.teammate.name } : {}),
      call: {
        step,
        missed: call.missed,
        ...(call.duration_seconds === null ? {} : { seconds: call.duration_seconds }),
        ...(call.waited_seconds ? { waited: call.waited_seconds } : {}),
      },
    },
  ];
}

/*
 * withCalls returns the messages with the lines about calls among them,
 * in the order it all happened. Stored are the messages as the server
 * sent them, which know their exact time.
 */
export function withCalls(
  messages: Message[],
  stored: ApiMessage[],
  conversation: string | undefined,
  now: number,
): Message[] {
  const sent = new Map(stored.map((m) => [m.id, Date.parse(m.created_at)]));
  const waiting = [...(known.get(conversation ?? "") ?? [])];
  const out: Message[] = [];
  for (const message of messages) {
    const at = sent.get(message.id ?? "") ?? 0;
    while (waiting[0] && Date.parse(waiting[0].created_at) <= at) {
      out.push(...waiting.splice(0, 1).flatMap((call) => toLine(call, now)));
    }
    out.push(message);
  }

  return [...out, ...waiting.flatMap((call) => toLine(call, now))];
}
