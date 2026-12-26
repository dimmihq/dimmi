/*
 * The inbox: lists of conversations, one conversation and its messages,
 * and what a teammate does there.
 */
import { infiniteQueryOptions, queryOptions } from "@tanstack/react-query";
import { randomUUID } from "expo-crypto";

import { queryClient } from "../query";
import { session } from "../session";
import { authConfigQuery, knowsApp } from "./auth";
import { request, requestBody } from "./client";

export type ConversationStatus = "open" | "snoozed" | "closed";
export const priorities = ["none", "low", "medium", "high", "urgent"] as const;
export type Priority = (typeof priorities)[number];

export interface Person {
  id: string;
  name: string;
  avatar_url?: string | null;
}

export interface SLAClock {
  id: string;
  target: string;
  state: string;
  due_at: string;
  warn_at: string | null;
  paused_at: string | null;
  stopped_at: string | null;
}

export interface Conversation {
  id: string;
  number: number;
  subject: string | null;
  status: ConversationStatus;
  priority: Priority;
  unread: boolean;
  waiting_since: string | null;
  snoozed_until: string | null;
  last_message_at: string | null;
  channel: { id: string; type: string; name: string };
  contact: { id: string; name: string | null; email: string | null; avatar_url: string | null };
  company?: { id: string; name: string } | null;
  assignee: Person | null;
  last_message: { type: string; author: { type: string; name: string }; excerpt: string } | null;
  ai_state?: "off" | "active" | "handed_off";
  /* Only on lists, which ask for them. */
  ticket?: { id: string; reference: string; title: string; state_group: string } | null;
  sla_clock?: SLAClock | null;
  created_at: string;
}

export interface TimelineEvent {
  name: string;
  actor: { type: string; name: string };
  reason?: string;
  summary?: string;
  tags?: string[];
  to?: { member: Person | null; team: Person | null } | string | null;
  changes?: Record<string, [unknown, unknown]>;
  reference?: string;
  action?: { title: string };
  source?: { number: number };
  label?: string;
  comment?: string;
  to_agent?: { name: string };
  attribute?: { label: string };
  duration_seconds?: number;
  waited_seconds?: number;
  missed?: boolean;
}

export interface Attachment {
  id: string;
  filename: string;
  content_type: string;
  size_bytes: number;
  width: number | null;
  height: number | null;
  url: string | null;
  blocked: boolean;
}

export interface Message {
  id: string;
  conversation_id: string;
  type: "message" | "note" | "event";
  author: {
    type: "contact" | "member" | "agent" | "system" | "integration";
    id: string | null;
    name: string;
    avatar_url?: string | null;
  };
  body: string | null;
  body_format: "markdown" | "plain";
  delivery_status: string | null;
  delivery_error: string | null;
  scheduled_send_at?: string | null;
  event: TimelineEvent | null;
  deleted_at: string | null;
  deleted_by?: { name: string } | null;
  created_at: string;
  attachments?: Attachment[];
}

export interface SavedView {
  id: string;
  name: string;
  sort: string | null;
  status_filter: string | null;
}

export interface SnoozeChoice {
  key: string;
  label: string;
  until: string;
}

export interface SavedReply {
  id: string;
  title: string;
  body: string;
}

export interface Changes {
  status?: ConversationStatus;
  snooze_option?: string;
  snooze_preset?: "tomorrow";
  snoozed_until?: string;
  assignee_id?: string | null;
  priority?: Priority;
}

export const inboxKeys = {
  lists: (workspace: string) => ["workspace", workspace, "conversations"] as const,
  conversations: (workspace: string) => ["workspace", workspace, "conversation"] as const,
  conversation: (workspace: string, id: string) => ["workspace", workspace, "conversation", id] as const,
  messages: (workspace: string, id: string) => ["workspace", workspace, "conversation", id, "messages"] as const,
  clocks: (workspace: string, id: string) => ["workspace", workspace, "conversation", id, "clocks"] as const,
  counts: (workspace: string) => ["workspace", workspace, "conversation-counts"] as const,
  views: (workspace: string) => ["workspace", workspace, "conversation-views"] as const,
};

/*
 * ListFilter is one entry of the row above the inbox: a view, the status
 * it shows, its order when it has one of its own, and what was searched.
 */
export interface ListFilter {
  view: string;
  status: string;
  sort?: string | null;
  search?: string;
}

const pageSize = 30;

/*
 * serverKnowsApp reports whether the server is recent enough to have been
 * built with the app in mind.
 */
async function serverKnowsApp(): Promise<boolean> {
  const config = await queryClient.ensureQueryData(authConfigQuery(session.get().server));

  return knowsApp(config);
}

export function conversationsQuery(workspace: string, filter: ListFilter) {
  return infiniteQueryOptions({
    queryKey: [...inboxKeys.lists(workspace), filter],
    queryFn: async ({ pageParam }) => {
      const params = new URLSearchParams({
        "filter[view]": filter.view,
        "filter[status]": filter.status,
        limit: String(pageSize),
      });
      /* Servers from before the app refuse to include what they don't know. */
      if (await serverKnowsApp()) {
        params.set("include", "ticket,sla_clock");
      }
      if (filter.sort) {
        params.set("sort", filter.sort);
      }
      if (filter.search) {
        params.set("q", filter.search);
      }
      if (pageParam) {
        params.set("cursor", pageParam);
      }

      return requestBody<Conversation[]>("GET", `/conversations?${params.toString()}`, undefined, { workspace });
    },
    initialPageParam: "",
    getNextPageParam: (page) => page.meta?.next_cursor || undefined,
  });
}

export function conversationQuery(workspace: string, id: string) {
  return queryOptions({
    queryKey: inboxKeys.conversation(workspace, id),
    queryFn: () => request<Conversation>("GET", `/conversations/${encodeURIComponent(id)}`, undefined, { workspace }),
  });
}

/*
 * messagesQuery reads a conversation from its latest messages back. The
 * first page holds the newest, and each page is oldest first.
 */
export function messagesQuery(workspace: string, id: string) {
  return infiniteQueryOptions({
    queryKey: inboxKeys.messages(workspace, id),
    queryFn: ({ pageParam }) =>
      requestBody<Message[]>(
        "GET",
        `/conversations/${encodeURIComponent(id)}/messages?limit=50${pageParam ? `&before=${encodeURIComponent(pageParam)}` : ""}`,
        undefined,
        { workspace },
      ),
    initialPageParam: "",
    getNextPageParam: (page) => page.meta?.prev_cursor || undefined,
  });
}

export function clocksQuery(workspace: string, id: string) {
  return queryOptions({
    queryKey: inboxKeys.clocks(workspace, id),
    queryFn: () =>
      request<SLAClock[]>("GET", `/conversations/${encodeURIComponent(id)}/sla-clocks`, undefined, { workspace }),
  });
}

export function countsQuery(workspace: string) {
  return queryOptions({
    queryKey: inboxKeys.counts(workspace),
    queryFn: () =>
      request<{ views: { all: { open: number; capped: boolean }; mine: { open: number } } }>(
        "GET",
        "/conversation-counts",
        undefined,
        { workspace },
      ),
  });
}

export function viewsQuery(workspace: string) {
  return queryOptions({
    queryKey: inboxKeys.views(workspace),
    queryFn: () => request<SavedView[]>("GET", "/conversation-views", undefined, { workspace }),
    staleTime: 60_000,
  });
}

export function snoozeChoicesQuery(workspace: string, id: string) {
  return queryOptions({
    queryKey: [...inboxKeys.conversation(workspace, id), "snooze-options"],
    queryFn: () =>
      request<SnoozeChoice[]>("GET", `/snooze-options?conversation=${encodeURIComponent(id)}`, undefined, {
        workspace,
      }),
  });
}

export function savedRepliesQuery(workspace: string, search: string) {
  return queryOptions({
    queryKey: ["workspace", workspace, "saved-replies", search],
    queryFn: () =>
      request<SavedReply[]>("GET", `/saved-replies${search ? `?q=${encodeURIComponent(search)}` : ""}`, undefined, {
        workspace,
      }),
  });
}

/*
 * Write is one change a teammate makes: the workspace and the id the app
 * recognizes its own change by when it comes back over realtime.
 */
export interface Write {
  workspace: string;
  mutation: string;
}

export function updateConversation(write: Write, id: string, changes: Changes) {
  return request<Conversation>("PATCH", `/conversations/${encodeURIComponent(id)}`, changes, write);
}

/*
 * reply sends a reply after the workspace's short delay, so it can still
 * be taken back. The client id keeps a retried send from arriving twice.
 */
export function reply(write: Write, id: string, body: string, attachments: string[]) {
  return request<Message>(
    "POST",
    `/conversations/${encodeURIComponent(id)}/replies`,
    {
      body,
      client_message_id: randomUUID(),
      delay: true,
      ...(attachments.length > 0 ? { attachment_ids: attachments } : {}),
    },
    write,
  );
}

export function addNote(write: Write, id: string, body: string) {
  return request<Message>(
    "POST",
    `/conversations/${encodeURIComponent(id)}/notes`,
    { body, client_message_id: randomUUID() },
    write,
  );
}

/*
 * takeBack undoes a reply still waiting to leave and returns its text.
 */
export function takeBack(write: Write, id: string, message: string) {
  return request<{ body: string }>(
    "DELETE",
    `/conversations/${encodeURIComponent(id)}/messages/${encodeURIComponent(message)}`,
    undefined,
    write,
  );
}

export function retryDelivery(write: Write, id: string, message: string) {
  return request<Message>(
    "POST",
    `/conversations/${encodeURIComponent(id)}/messages/${encodeURIComponent(message)}/retry`,
    {},
    write,
  );
}

export function markRead(write: Write, id: string) {
  return request<unknown>("PATCH", `/conversations/${encodeURIComponent(id)}/read-state`, {}, write);
}

export function sendTyping(workspace: string, id: string, state: "start" | "stop") {
  return request<unknown>(
    "POST",
    `/conversations/${encodeURIComponent(id)}/typing-indicators`,
    { state, composer: "reply" },
    { workspace },
  );
}

export function uploadAttachment(workspace: string, file: Blob | Uint8Array, name: string, type: string) {
  return request<Attachment>("POST", `/attachments?filename=${encodeURIComponent(name)}`, file, {
    workspace,
    headers: { "Content-Type": type || "application/octet-stream" },
  });
}

/*
 * A draft lives on the server, so a reply started on the phone is there
 * in the dashboard. The server drops it once the reply is sent.
 */
export interface Draft {
  id: string;
  conversation_id: string | null;
  mode: "reply" | "note" | "new";
  body: string;
  client_updated_at: string;
}

export function draftsQuery(workspace: string) {
  return queryOptions({
    queryKey: ["workspace", workspace, "drafts"],
    queryFn: () => request<Draft[]>("GET", "/drafts", undefined, { workspace }),
  });
}

export function saveDraft(workspace: string, conversation: string, mode: "reply" | "note", body: string) {
  return request<Draft>(
    "POST",
    "/drafts?upsert=true",
    { conversation_id: conversation, mode, body, client_updated_at: new Date().toISOString() },
    { workspace },
  );
}

export function deleteDraft(workspace: string, id: string) {
  return request<void>("DELETE", `/drafts/${encodeURIComponent(id)}`, undefined, { workspace });
}
