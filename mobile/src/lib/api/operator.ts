/*
 * Operator, the team's own agent: the person's threads with it, what they
 * ask, the replies it drafts and the changes it proposes. An answer
 * streams on the person's own channel while the request waits.
 */
import { queryOptions } from "@tanstack/react-query";

import { request } from "./client";

export interface OperatorSettings {
  enabled: boolean;
  /* Missing on servers from before the app, which means it is on. */
  draft_on_open?: boolean;
}

export interface OperatorStep {
  tool: string;
  summary: string;
  ok: boolean;
  draft?: string;
  changeset_id?: string;
}

export interface OperatorMessage {
  id: string;
  role: "user" | "assistant";
  body: string;
  steps: OperatorStep[];
  status: "done" | "stopped" | "failed";
  created_at: string;
}

export type ChangesetStatus = "pending" | "applied" | "declined" | "reverted" | "failed";

export interface OperatorChangeset {
  id: string;
  message_id: string | null;
  title: string;
  reason: string;
  status: ChangesetStatus;
  error: string | null;
  operations: { kind: string; label: string; text?: string }[];
}

export interface OperatorThread {
  id: string;
  conversation_id: string | null;
  messages: OperatorMessage[];
  changesets: OperatorChangeset[];
}

export const operatorKeys = {
  settings: (workspace: string) => ["workspace", workspace, "operator", "settings"] as const,
  thread: (workspace: string, conversation: string | null) =>
    ["workspace", workspace, "operator", "thread", conversation ?? "workspace"] as const,
};

export function operatorSettingsQuery(workspace: string) {
  return queryOptions({
    queryKey: operatorKeys.settings(workspace),
    queryFn: () => request<OperatorSettings>("GET", "/operator/settings", undefined, { workspace }),
    staleTime: 60_000,
  });
}

/*
 * operatorThreadQuery opens, or reads, the person's latest thread about a
 * conversation, or about the whole workspace when none is named.
 */
export function operatorThreadQuery(workspace: string, conversation: string | null) {
  return queryOptions({
    queryKey: operatorKeys.thread(workspace, conversation),
    queryFn: () => openThread(workspace, conversation, false),
    staleTime: 30_000,
  });
}

export function openThread(workspace: string, conversation: string | null, fresh: boolean) {
  return request<OperatorThread>(
    "POST",
    "/operator/threads",
    { ...(conversation ? { conversation_id: conversation } : {}), ...(fresh ? { fresh } : {}) },
    { workspace },
  );
}

export function askOperator(
  workspace: string,
  thread: string,
  body: string,
  conversation: string | null,
  signal?: AbortSignal,
) {
  return request<{ message: OperatorMessage }>(
    "POST",
    `/operator/threads/${encodeURIComponent(thread)}/messages`,
    { body, ...(conversation ? { viewing: { page: "conversation", id: conversation } } : {}) },
    { workspace, signal },
  );
}

export type ReportReason = "offensive" | "wrong" | "private" | "other";

export function reportAnswer(
  workspace: string,
  thread: string,
  message: string,
  reason: ReportReason,
  details: string,
) {
  return request<void>(
    "POST",
    `/operator/threads/${encodeURIComponent(thread)}/messages/${encodeURIComponent(message)}/reports`,
    { reason, ...(details ? { details } : {}) },
    { workspace },
  );
}

/*
 * briefConversation asks what the customer needs, what happened and what
 * comes next. From the app a brief stays in the person's own thread.
 */
export function briefConversation(workspace: string, conversation: string, thread: string, signal?: AbortSignal) {
  return request<OperatorThread>(
    "POST",
    `/conversations/${encodeURIComponent(conversation)}/operator/brief`,
    { thread_id: thread },
    { workspace, signal },
  );
}

export type Decision = "applications" | "declines" | "reversions";

export function decideChangeset(workspace: string, id: string, decision: Decision) {
  return request<OperatorChangeset>(
    "POST",
    `/operator/changesets/${encodeURIComponent(id)}/${decision}`,
    {},
    { workspace },
  );
}
