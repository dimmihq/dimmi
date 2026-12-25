/*
 * useReplyDraft is the reply Operator suggests when the person opens a
 * conversation that waits for one. A draft written since the customer's
 * last message is used again; otherwise Operator writes one, once per
 * message, in the person's own thread. A workspace can turn this off.
 */
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";

import type { Conversation, Message } from "@/lib/api/inbox";
import { askOperator, operatorKeys, operatorSettingsQuery, operatorThreadQuery } from "@/lib/api/operator";
import { Store, useStore } from "@/lib/store";

const ask = "Draft a reply";

type Standing = "drafting" | "done" | "dismissed";

const standings = new Store<Record<string, Standing>>({});

/* The drafts seen, by the message they answer, so starting a new chat with Operator keeps them. */
const drafts = new Store<Record<string, string>>({});

function mark(message: string, standing: Standing) {
  standings.set({ ...standings.get(), [message]: standing });
}

/*
 * unanswered is the customer's last message when the conversation waits
 * on the team: open, and with nobody, the AI agent included, answering.
 */
export function unanswered(conversation: Conversation | undefined, newest: Message[]): Message | null {
  if (conversation?.status !== "open" || !conversation.waiting_since || conversation.ai_state === "active") {
    return null;
  }
  const last = newest.find((message) => message.type === "message" && !message.deleted_at);

  return last?.author.type === "contact" ? last : null;
}

export function useReplyDraft(workspace: string, conversation: Conversation | undefined, newest: Message[]) {
  const client = useQueryClient();
  const id = conversation?.id ?? "";
  const waiting = unanswered(conversation, newest);
  const { data: settings } = useQuery(operatorSettingsQuery(workspace));
  const wanted = waiting !== null && settings?.enabled === true && settings.draft_on_open !== false;
  const { data: thread } = useQuery({ ...operatorThreadQuery(workspace, id), enabled: wanted });
  const standing = useStore(standings)[waiting?.id ?? ""];
  const kept = useStore(drafts)[waiting?.id ?? ""] ?? null;
  const written = waiting
    ? (thread?.messages
        .filter((message) => message.created_at > waiting.created_at)
        .flatMap((message) => message.steps.flatMap((step) => (step.draft ? [step.draft] : [])))
        .at(-1) ?? null)
    : null;
  const draft = written ?? kept;
  /* An answer without a draft means Operator had nothing to suggest. */
  const asked =
    waiting !== null &&
    thread?.messages.some((message, at) => {
      const answer = thread.messages[at + 1];

      return message.created_at > waiting.created_at && message.body === ask && answer?.status === "done";
    }) === true;
  const threadId = thread?.id;
  const waitingId = waiting?.id;
  const missing = wanted && draft === null && !asked && standing === undefined;

  useEffect(() => {
    if (!missing || !threadId || !waitingId) {
      return;
    }
    mark(waitingId, "drafting");
    askOperator(workspace, threadId, ask, id)
      .catch(() => undefined)
      .then(() => client.invalidateQueries({ queryKey: operatorKeys.thread(workspace, id) }))
      .finally(() => {
        if (standings.get()[waitingId] === "drafting") {
          mark(waitingId, "done");
        }
      });
  }, [client, id, missing, threadId, waitingId, workspace]);

  useEffect(() => {
    if (waitingId && written && drafts.get()[waitingId] !== written) {
      drafts.set({ ...drafts.get(), [waitingId]: written });
    }
  }, [waitingId, written]);

  const shown = wanted && standing !== "dismissed" && (draft !== null || standing === "drafting");

  return { shown, draft, dismiss: () => waitingId && mark(waitingId, "dismissed") };
}
