/*
 * How the app words times: how long ago, how long a customer has waited,
 * and how long until a reply is due.
 */
import type { SLAClock } from "./api/inbox";

const minute = 60_000;

/*
 * span is a length of time in its largest unit that reads well.
 */
export function span(ms: number): string {
  const minutes = Math.max(1, Math.floor(ms / minute));
  if (minutes < 60) {
    return `${minutes} min`;
  }
  const hours = Math.floor(minutes / 60);
  if (hours < 24) {
    return `${hours} h`;
  }

  return `${Math.floor(hours / 24)} d`;
}

/*
 * ago is how long ago a moment was, short: now, 5 min, 3 h, 2 d, then
 * its date.
 */
export function ago(iso: string | null, now = Date.now()): string {
  if (!iso) {
    return "";
  }
  const passed = now - Date.parse(iso);
  if (passed < minute) {
    return "now";
  }
  if (passed < 7 * 24 * 60 * minute) {
    return span(passed);
  }

  return new Date(iso).toLocaleDateString(undefined, { day: "numeric", month: "short" });
}

/*
 * clockTime is when a message was sent: its time today, its date and time
 * before that.
 */
export function clockTime(iso: string, now = new Date()): string {
  const at = new Date(iso);
  const time = at.toLocaleTimeString(undefined, { hour: "numeric", minute: "2-digit" });
  if (at.toDateString() === now.toDateString()) {
    return time;
  }

  return `${at.toLocaleDateString(undefined, { day: "numeric", month: "short" })}, ${time}`;
}

const targets: Record<string, string> = {
  first_reply: "First reply",
  next_reply: "Next reply",
  follow_up: "Follow-up",
  resolution: "Resolution",
};

export interface Due {
  /* What is promised, such as First reply. */
  target: string;
  /* How it stands, such as due in 20 min or overdue by 1 h. */
  text: string;
  /* The same in a row's few letters, such as Due in 20 min. */
  short: string;
  tone: "calm" | "soon" | "late";
}

/*
 * dueOf words a running clock, or returns null for one that is paused or
 * over. It is soon once the policy's warning has passed.
 */
export function dueOf(clock: SLAClock | null | undefined, now = Date.now()): Due | null {
  if (!clock || clock.stopped_at || clock.paused_at) {
    return null;
  }
  const left = Date.parse(clock.due_at) - now;
  const target = targets[clock.target] ?? "Reply";
  if (left <= 0) {
    return { target, text: `overdue by ${span(-left)}`, short: `Overdue by ${span(-left)}`, tone: "late" };
  }
  const warned = clock.warn_at !== null && Date.parse(clock.warn_at) <= now;

  return { target, text: `due in ${span(left)}`, short: `Due in ${span(left)}`, tone: warned ? "soon" : "calm" };
}

/*
 * nextClock is the running clock that falls due first.
 */
export function nextClock(clocks: SLAClock[] | undefined): SLAClock | null {
  const running = (clocks ?? []).filter((clock) => !clock.stopped_at && !clock.paused_at);

  return running.sort((a, b) => a.due_at.localeCompare(b.due_at))[0] ?? null;
}
