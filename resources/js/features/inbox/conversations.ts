/*
 * How the inbox names and dates what the API returns: a customer by name,
 * then address, then as a customer; times as how long ago they were; and
 * a timeline entry as the kind of bubble the thread draws for it.
 */
import { useSuspenseQuery } from "@tanstack/react-query";
import type { ActionCall } from "@/features/ai/actions/api";
import { actionCallOf, callEventText, callOfEvent, isOpen } from "@/features/ai/actions/format";
import { useCurrentWorkspace } from "@/features/shell/workspace";
import { toolByLabel } from "@/features/tickets/issues/tools";
import { meQuery } from "@/lib/api/auth";
import type {
  Attachment,
  ContactSummary,
  Conversation,
  MentionRef,
  Message,
  Reaction,
  TimelineEvent,
} from "@/lib/api/inbox";
import { formatRelative } from "@/lib/i18n/format";

/*
 * useInbox returns the workspace the inbox works in and the person
 * reading it.
 */
export function useInbox() {
  const { data: me } = useSuspenseQuery(meQuery);
  const { current } = useCurrentWorkspace(me?.workspaces ?? []);

  return { workspace: current?.id ?? "", me: me?.user.name ?? "You", userId: me?.user.id ?? "" };
}

export function customerName(contact: ContactSummary): string {
  return contact.name ?? contact.email ?? "Customer";
}

export function subjectOf(conversation: Conversation): string {
  return conversation.subject ?? conversation.last_message?.excerpt ?? `Conversation #${conversation.number}`;
}

/*
 * ago says how long ago a moment was, in the reader's language: "Just
 * now" under a minute, then minutes, hours and so on.
 */
export function ago(iso: string | null, now = Date.now()): string {
  if (!iso) {
    return "";
  }
  if (now - new Date(iso).getTime() < 60_000) {
    return "Just now";
  }

  return formatRelative(iso, { now, style: "short" });
}

/*
 * waitedFor says how long since the moment, in the shortest unit that
 * reads well: minutes, hours, then days.
 */
export function waitedFor(iso: string, now = Date.now()): string {
  const minutes = Math.max(0, Math.floor((now - new Date(iso).getTime()) / 60_000));
  if (minutes < 60) {
    return `${Math.max(minutes, 1)} m`;
  }
  if (minutes < 1440) {
    return `${Math.floor(minutes / 60)} h`;
  }

  return `${Math.floor(minutes / 1440)} d`;
}

/*
 * A thread entry is a timeline entry as the thread draws it: from the
 * customer, from a teammate, from dimmi (the agent that answers
 * customers), an internal note, or an event such as a handover.
 */
/*
 * ThreadEntry is one entry as the thread shows it. A said entry carries
 * how its text is read, Markdown or plain words, and for received email
 * whether more of it can be opened and whether its body was cut short.
 * Failed holds why a reply never reached the customer, null otherwise.
 * Files are what the message carries. Call is an action the agent asked
 * to run, drawn as a card under its reply while it waits on someone; a
 * call entry is the timeline's line for its decision or outcome.
 */
export type ThreadEntry =
  | {
      kind: "customer" | "teammate" | "dimmi" | "note";
      id: string;
      author: string;
      /* The author's picture, when the author is a teammate with one. */
      avatar?: string;
      at: string;
      iso?: string;
      seenAt?: string | null;
      text: string;
      format: Message["body_format"];
      original: boolean;
      truncated: boolean;
      failed: string | null;
      redacted?: number;
      held?: boolean;
      authorId?: string | null;
      edited?: boolean;
      deletedAtSource?: boolean;
      mentions?: MentionRef[];
      reactions?: Reaction[];
      files: Attachment[];
      call?: ActionCall;
      broadcast?: { id: string; name: string };
      tool?: string;
    }
  | { kind: "event"; id: string; at: string; iso?: string; text: string }
  | { kind: "call"; id: string; at: string; iso?: string; call: ActionCall }
  | { kind: "transfer"; id: string; at: string; iso?: string; from: string; to: string; why: string };

const statusWords: Record<string, string> = {
  "conversation.closed": "closed the conversation",
  "conversation.reopened": "reopened the conversation",
  "conversation.snoozed": "snoozed the conversation",
  "conversation.unsnoozed": "woke the conversation up",
  "conversation.marked_spam": "marked the conversation as spam",
  "conversation.unmarked_spam": "took the conversation out of spam",
  "conversation.updated": "updated the conversation",
  "conversation.ticket_created": "turned the conversation into a ticket",
};

/*
 * handoffWords says why the agent handed a conversation over, by the
 * reason the handoff recorded.
 */
const handoffWords: Record<string, string> = {
  customer_requested: "the customer asked for a person",
  unknown: "it had no answer",
  unknown_streak: "it had no answer several times",
  max_replies: "it reached its reply limit",
  conversation_cost: "it reached its cost limit",
  frustration: "the customer seemed frustrated",
  feedback: "the customer said the answer did not help",
  abusive: "the message was abusive",
  safety: "the topic needs a person",
  unsupported_language: "it does not answer in this language",
  asked_for_human: "the customer asked for a person",
  no_answer: "it had no answer",
  low_confidence: "it was not sure of its answer",
  sensitive_topic: "the topic needs a person",
  turned_off_by_teammate: "a teammate turned AI off",
  turned_off_by_workflow: "a workflow turned AI off",
};

/*
 * renamedTo returns the new subject an update event gave the
 * conversation, if it changed the subject.
 */
function renamedTo(event: TimelineEvent): string | null {
  const subject = event.changes?.subject?.[1];
  if (event.name !== "conversation.updated" || typeof subject !== "string" || subject === "") {
    return null;
  }
  return subject;
}

/*
 * handoffText says that the agent handed the conversation over, and why
 * when the reason is known; null for any other event.
 */
function handoffText(event: TimelineEvent): string | null {
  if (event.name !== "ai.handoff_requested") {
    return null;
  }
  const agent = event.actor.type === "agent" && event.actor.name ? event.actor.name : "The AI agent";
  const why = handoffWords[event.reason ?? ""];

  return `${agent} handed the conversation to the team${why ? `: ${why}` : ""}`;
}

/*
 * transferText says that one AI agent handed the conversation to
 * another, and why; null for any other event.
 */
function transferText(event: TimelineEvent): string | null {
  if (event.name !== "ai.agent_transferred") {
    return null;
  }
  const from = event.actor.name || "The AI agent";
  const to = event.to_agent?.name || "another agent";

  return `${from} transferred the conversation to ${to}${event.summary ? `: ${event.summary}` : ""}`;
}

/*
 * ticketText names the ticket a conversation became; null for any other
 * event.
 */
function ticketText(event: TimelineEvent): string | null {
  if (event.name !== "conversation.ticket_created" || !event.reference) {
    return null;
  }

  return `${event.actor.name || "dimmi"} turned the conversation into ticket ${event.reference}`;
}

/*
 * eventText says in words what an event entry records.
 */
export function eventText(event: TimelineEvent): string {
  return attributeText(event) ?? handoffText(event) ?? transferText(event) ?? ticketText(event) ?? changeText(event);
}

/*
 * attributeValueText words a conversation attribute's value for the
 * timeline: options and text as written, yes or no, and how many files;
 * a linked contact or company by what it is.
 */
function attributeValueText(value: unknown): string {
  if (typeof value === "boolean") {
    return value ? "Yes" : "No";
  }
  if (Array.isArray(value)) {
    const files = value.every((v) => typeof v === "string" && v.startsWith("att_"));
    return files ? (value.length === 1 ? "1 file" : `${value.length} files`) : value.join(", ");
  }
  if (typeof value === "string" && /^(ctc|cmp)_[0-9a-z]{26}$/.test(value)) {
    return value.startsWith("ctc_") ? "a contact" : "a company";
  }

  return String(value);
}

/*
 * attributeText says a conversation attribute was set or cleared, and by
 * whom: a teammate, the AI or a workflow; null for any other event.
 */
export function attributeText(event: TimelineEvent): string | null {
  if (event.name !== "conversation.attribute_changed" || !event.attribute) {
    return null;
  }
  const who = event.by === "ai" ? "the AI" : event.actor.name || "dimmi";
  const to = (event as { to?: unknown }).to;
  if (to === null || to === undefined) {
    return `${event.attribute.label} cleared by ${who}`;
  }

  return `${event.attribute.label} set to ${attributeValueText(to)} by ${who}`;
}

/*
 * changeText words a change to the conversation itself: who holds it,
 * its priority, subject, tags and status.
 */
function changeText(event: TimelineEvent): string {
  const actor = event.actor.name || "dimmi";
  if (event.name === "conversation.assigned" && typeof event.to !== "string") {
    const to = event.to?.member?.name ?? event.to?.team?.name;
    return to ? `${actor} assigned the conversation to ${to}` : `${actor} unassigned the conversation`;
  }
  if (event.name === "conversation.priority_changed") {
    return event.to === "none" ? `${actor} removed the priority` : `${actor} set the priority to ${event.to}`;
  }

  const renamed = renamedTo(event);
  if (renamed) {
    return `${actor} renamed the conversation to “${renamed}”`;
  }

  if (event.name === "conversation.tagged") {
    return `${actor} tagged the conversation ${(event.tags ?? []).join(", ")}`;
  }
  if (event.name === "conversation.untagged") {
    return `${actor} removed the tag ${(event.tags ?? []).join(", ")}`;
  }

  return `${actor} ${statusWords[event.name] ?? "changed the conversation"}`;
}

/*
 * ratingFaces are the five faces a customer picks from, worst first.
 */
export const ratingFaces = ["😠", "🙁", "😐", "🙂", "😍"];

/*
 * ratedText says how the customer rated the conversation, with their
 * comment when they left one; null for any other event.
 */
export function ratedText(event: TimelineEvent): string | null {
  if (event.name !== "conversation.rated") {
    return null;
  }
  const actor = event.actor.name || "The customer";
  const face = ratingFaces[(event.score ?? 0) - 1] ?? "";
  const said = `${actor} rated the conversation ${face} ${event.label ?? ""}`.trim();

  return event.comment ? `${said}: “${event.comment}”` : said;
}

/*
 * callText says that a voice call started, that a teammate picked it up,
 * or how it ended; null for any other event.
 */
export function callText(event: TimelineEvent): string | null {
  if (event.name === "call.started") {
    return `${event.actor.name || "The customer"} started a call`;
  }
  if (event.name === "call.answered") {
    return `${event.actor.name || "A teammate"} picked up the call`;
  }
  if (event.name !== "call.ended") {
    return null;
  }
  const length = (seconds: number) => `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, "0")}`;
  const missed = event.missed || event.reason === "unanswered";

  return [
    `Call ended after ${length(event.duration_seconds ?? 0)}`,
    event.waited_seconds ? `Waited ${length(event.waited_seconds)}` : "",
    missed ? "Nobody picked up" : "",
  ]
    .filter(Boolean)
    .join(". ");
}

/*
 * mergedText says which conversation a merge folded into this one, or
 * null for any other event.
 */
export function mergedText(event: TimelineEvent): string | null {
  if (event.name !== "conversation.merged") {
    return null;
  }
  return `${event.actor.name || "dimmi"} merged #${event.source?.number ?? "?"} into this conversation`;
}

/*
 * filesOf returns the files the message carries.
 */
function filesOf(message: Message): Attachment[] {
  return message.attachments ?? [];
}

/*
 * eventEntry is an event as the thread draws it: a call's decision or
 * outcome as its line, anything else as words.
 */
function eventEntry(message: Message, event: TimelineEvent): ThreadEntry {
  const at = ago(message.created_at);
  const decided = callOfEvent(event);
  if (decided) {
    return { kind: "call", id: message.id, at, iso: message.created_at, call: decided };
  }
  if (event.name === "ai.agent_transferred") {
    return {
      kind: "transfer",
      id: message.id,
      at,
      iso: message.created_at,
      from: event.actor.name || "The AI agent",
      to: event.to_agent?.name || "another agent",
      why: event.summary ?? "",
    };
  }
  const closedWhy: Record<string, string> = {
    source_deleted: "Closed: the customer deleted their message",
    contact_solved: "Closed: the customer marked it solved",
  };
  const closed = event.name === "conversation.closed" ? closedWhy[event.reason ?? ""] : undefined;

  return {
    kind: "event",
    id: message.id,
    at,
    iso: message.created_at,
    text:
      closed ?? callEventText(event) ?? callText(event) ?? mergedText(event) ?? ratedText(event) ?? eventText(event),
  };
}

/*
 * waitingCall is the call a reply reports while it still waits on
 * someone; once decided, the timeline's own entry shows it.
 */
function waitingCall(message: Message): ActionCall | null {
  const reported = actionCallOf(message.ai);

  return reported && isOpen(reported.state) ? reported : null;
}

export function toEntry(message: Message): ThreadEntry {
  const at = ago(message.created_at);
  const iso = message.created_at;
  if (message.type === "event" && message.event) {
    return eventEntry(message, message.event);
  }
  const call = waitingCall(message);
  if (message.deleted_at) {
    const by = message.deleted_by?.name;
    return { kind: "event", id: message.id, at, iso, text: by ? `Message deleted by ${by}` : "Message deleted" };
  }
  const said = {
    id: message.id,
    author: message.author.name,
    ...(message.author.avatar_url ? { avatar: message.author.avatar_url } : {}),
    at,
    iso,
    text: message.body ?? "",
    format: message.body_format ?? "markdown",
    original: message.has_original ?? false,
    truncated: message.truncated ?? false,
    failed: message.delivery_status === "failed" ? (message.delivery_error ?? "") : null,
    authorId: message.author.id,
    deletedAtSource: Boolean(message.source_deleted_at),
    files: filesOf(message),
    ...(call ? { call } : {}),
    ...(message.broadcast ? { broadcast: message.broadcast } : {}),
  } as const;
  const redacted = message.redactions?.reduce((total, hit) => total + hit.count, 0);

  return byAuthor(message, redacted ? { ...said, redacted } : said);
}

type SaidFields = Omit<Extract<ThreadEntry, { author: string }>, "kind">;

/*
 * toolOf names the linked tool a note came from, such as a comment
 * synced from Linear, which dimmi writes in the tool's name.
 */
export function toolOf(authorType: string, name: string): string | undefined {
  return authorType === "system" || authorType === "integration" ? toolByLabel(name) : undefined;
}

/*
 * byAuthor finishes a said entry by who wrote it: a note keeps its
 * mentions and reactions, and a reply to the customer when they saw it.
 */
function byAuthor(message: Message, said: SaidFields): ThreadEntry {
  if (message.type === "note") {
    const tool = toolOf(message.author.type, message.author.name);

    return {
      kind: "note",
      ...said,
      ...(tool ? { tool } : {}),
      edited: Boolean(message.edited_at),
      mentions: message.mentions ?? [],
      reactions: message.reactions ?? [],
    };
  }
  if (message.author.type === "contact") {
    return { kind: "customer", ...said, edited: Boolean(message.edited_at) };
  }
  if (message.author.type === "agent") {
    return { kind: "dimmi", ...said, seenAt: message.read_at ?? null };
  }

  return { kind: "teammate", ...said, seenAt: message.read_at ?? null, held: Boolean(message.scheduled_send_at) };
}
