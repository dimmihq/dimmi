/*
 * Where the visitor's latest message stands, for the line under a thread.
 * It loads with the thread chunk.
 */
import type { Message as ApiMessage, Seen } from "../client/store";
import { Delivery } from "../components/thread";
import type { Message } from "../content";

/*
 * delivery says where the visitor's latest message stands, under it:
 * sending, not delivered with a way to send it again, seen once a
 * teammate read it, or else sent. A conversation the team spoke in last
 * needs no line, and neither does what was said on a call that has moved
 * on since: it was heard. One refused for want of an email asks for the
 * email instead.
 */
export function delivery(
  entries: Message[],
  stored: ApiMessage[],
  seen: Seen | undefined,
  texts: Record<string, string>,
): string {
  const last = stored.at(-1);
  if (last?.author.type !== "contact" || last.failed === "email_required") {
    return "";
  }
  const state = standing(last, seen);
  if (entries.at(-1)?.from === "call" && (state === "seen" || state === "sent")) {
    return "";
  }

  return String(Delivery({ state, texts, retry: last.client_id ?? undefined, when: entries.at(-1)?.at }));
}

function standing(message: ApiMessage, seen: Seen | undefined): "sending" | "failed" | "seen" | "sent" {
  if (message.sending) {
    return "sending";
  }
  if (message.failed) {
    return "failed";
  }

  return seen && Date.parse(seen.at) >= Date.parse(message.created_at) ? "seen" : "sent";
}
