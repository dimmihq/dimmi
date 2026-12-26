import type { Wait } from "./call/line";

/*
 * The words of a call. The server sends them in the visitor's language with
 * the rest of the messenger's; these are what a preview shows. They stay
 * out of the core, which every page loads, because few visitors call.
 */
export const callTexts = {
  call_connecting: "Connecting…",
  call_listening: "Listening",
  call_ringing: "Finding a teammate…",
  call_waiting: "Waiting for a teammate",
  call_next: "You are next in the queue",
  call_place: "You are number {place} in the queue",
  call_wait: "About {min} to {max} minutes",
  call_wait_short: "Less than {max} minutes",
  call_notice_wait: "Your microphone is off until a teammate joins. Keep this page open.",
  call_music_off: "Turn music off",
  call_music_on: "Turn music on",
  call_chat: "Reply to me in the chat instead",
  call_will_reply: "The team has your question and will reply here.",
  call_on_line: "On the line",
  call_notice_ai: "An AI agent answers. The call is written down in this chat.",
  call_notice: "The call is written down in this chat.",
  call_mute: "Mute",
  call_unmute: "Unmute",
  call_end: "End call",
  call_ended: "Call ended",
  call_unanswered: "Nobody could pick up just now. Carry on here in the chat.",
  call_blocked: "Allow the microphone in your browser, then try again.",
  call_busy: "All lines are busy. Try again in a few minutes.",
  call_lost: "The call dropped. Carry on here in the chat.",
};

export type CallTexts = typeof callTexts & { ai_agent: string };

/*
 * clock writes a length the way a phone does: 0:07, 12:40.
 */
export function clock(seconds: number): string {
  return `${Math.floor(seconds / 60)}:${String(Math.floor(seconds) % 60).padStart(2, "0")}`;
}

/*
 * expected is how long a waiting visitor will wait, as far as the server
 * can tell.
 */
export function expected(wait: Wait | undefined, texts: CallTexts): string {
  if (!wait) {
    return texts.call_waiting;
  }
  const words = wait.min > 0 ? texts.call_wait : texts.call_wait_short;

  return words.replace("{min}", String(wait.min)).replace("{max}", String(wait.max));
}

/*
 * problem is the line for a call that did not end the usual way, or
 * nothing when it did.
 */
export function problem(reason: string | undefined, texts: CallTexts): string | undefined {
  const lines: Record<string, string> = {
    blocked: texts.call_blocked,
    unanswered: texts.call_unanswered,
    calls_busy: texts.call_busy,
    chat: texts.call_will_reply,
  };
  const usual = ["", "visitor", "teammate", "agent", "time_limit"];

  return lines[reason ?? ""] ?? (usual.includes(reason ?? "") ? undefined : texts.call_lost);
}
