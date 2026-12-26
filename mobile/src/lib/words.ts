/*
 * How the app names what the server returns: customers, conversations,
 * where they came from, and what happened in them.
 */
import type { Conversation, Message, Priority, TimelineEvent } from "./api/inbox";
import type { StateGroup } from "./api/tickets";

export function customerName(contact: Conversation["contact"]): string {
  return contact.name || contact.email || "Customer";
}

export function firstName(name: string): string {
  return name.includes("@") ? name : (name.split(" ")[0] ?? name);
}

export function subjectOf(conversation: Conversation): string {
  return conversation.subject || conversation.last_message?.excerpt || `Conversation #${conversation.number}`;
}

export const priorityWords: Record<Priority, string> = {
  none: "None",
  low: "Low",
  medium: "Medium",
  high: "High",
  urgent: "Urgent",
};

const channelWords: Record<string, string> = {
  email: "Email",
  widget: "Messenger",
  whatsapp: "WhatsApp",
  slack: "Slack",
  instagram: "Instagram",
  facebook: "Facebook Messenger",
  api: "API",
};

export function channelWord(channel: Conversation["channel"]): string {
  return channelWords[channel.type] ?? channel.name;
}

export const groupTones: Record<StateGroup, "neutral" | "blue" | "yellow" | "purple" | "lime"> = {
  submitted: "neutral",
  in_progress: "blue",
  waiting_customer: "yellow",
  waiting_team: "purple",
  resolved: "lime",
};

const statusWords: Record<string, string> = {
  "conversation.closed": "closed the conversation",
  "conversation.reopened": "reopened the conversation",
  "conversation.snoozed": "snoozed the conversation",
  "conversation.unsnoozed": "woke the conversation up",
  "conversation.marked_spam": "marked the conversation as spam",
  "conversation.unmarked_spam": "took the conversation out of spam",
};

function assignedText(actor: string, to: TimelineEvent["to"]): string {
  const target = typeof to === "object" ? (to?.member?.name ?? to?.team?.name) : undefined;

  if (target && target === actor) {
    return `${actor} took the conversation`;
  }

  return target ? `${actor} assigned the conversation to ${target}` : `${actor} unassigned the conversation`;
}

function callText(event: TimelineEvent): string {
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

const wording: Record<string, (event: TimelineEvent, actor: string) => string> = {
  "conversation.assigned": (event, actor) => assignedText(actor, event.to),
  "conversation.priority_changed": (event, actor) =>
    event.to === "none" ? `${actor} removed the priority` : `${actor} set the priority to ${String(event.to)}`,
  "conversation.tagged": (event, actor) => `${actor} added ${(event.tags ?? []).join(", ")}`,
  "conversation.untagged": (event, actor) => `${actor} removed ${(event.tags ?? []).join(", ")}`,
  "conversation.ticket_created": (event, actor) =>
    event.reference ? `${actor} made ticket ${event.reference}` : `${actor} made a ticket`,
  "conversation.merged": (event, actor) => `${actor} merged #${event.source?.number ?? "?"} into this conversation`,
  "conversation.rated": (event, actor) =>
    `${actor} rated the conversation ${event.label ?? ""}${event.comment ? `: “${event.comment}”` : ""}`,
  "conversation.attribute_changed": (event, actor) => `${actor} changed ${event.attribute?.label ?? "a detail"}`,
  "ai.handoff_requested": (_, actor) => `${actor} handed the conversation to the team`,
  "ai.agent_transferred": (event, actor) =>
    `${actor} transferred the conversation to ${event.to_agent?.name ?? "another agent"}`,
  "call.started": (event) => `${event.actor.name || "The customer"} started a call`,
  "call.answered": (_, actor) => `${actor} picked up the call`,
  "call.ended": (event) => callText(event),
};

/*
 * eventText says in words what an event in a thread records.
 */
export function eventText(event: TimelineEvent): string {
  const actor = event.actor.name || "dimmi";
  const words = wording[event.name];
  if (words) {
    return words(event, actor);
  }
  if (event.name.startsWith("ai.action_call_") && event.action) {
    return `${event.action.title}: ${event.name.slice("ai.action_call_".length).replace(/_/g, " ")}`;
  }
  const renamed = event.changes?.subject?.[1];
  if (typeof renamed === "string" && renamed !== "") {
    return `${actor} renamed the conversation to “${renamed}”`;
  }

  return `${actor} ${statusWords[event.name] ?? "changed the conversation"}`;
}

/*
 * eventLine is the line a message shows as when it is an event or was
 * deleted, or null when it is something somebody said.
 */
export function eventLine(message: Message): string | null {
  if (message.deleted_at) {
    return message.deleted_by ? `${message.deleted_by.name} deleted a message` : "Message deleted";
  }

  return message.type === "event" && message.event ? eventText(message.event) : null;
}
