/*
 * useReplyDraft is the reply Operator suggests when the person opens a
 * conversation that waits for one. A draft written since the customer's
 * last message is used again; otherwise Operator writes one, once per
 * message, in the person's own thread. A workspace can turn this off, and
 * nothing is asked before the person allows AI.
 */
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";

import type { Conversation, Message } from "@/lib/api/inbox";
import { askOperator, operatorKeys, operatorSettingsQuery, operatorThreadQuery } from "@/lib/api/operator";
import { useSession } from "@/lib/session";
import { Store, useStore } from "@/lib/store";

const ask = "Draft a reply";

/* A draft and the answer of Operator's it is in. */
interface Draft {
  text: string;
  thread: string;
  message: string;
}

type Standing = "drafting" | "done" | "dismissed";

const standings = new Store<Record<string, Standing>>({});

/* The drafts seen, by the message they answer, so starting a new chat with Operator keeps them. */
const drafts = new Store<Record<string, Draft>>({});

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
  const { ai } = useSession();
  const offered = waiting !== null && settings?.enabled === true && settings.draft_on_open !== false;
  const wanted = offered && ai === true;
  const { data: thread } = useQuery({ ...operatorThreadQuery(workspace, id), enabled: wanted });
  const standing = useStore(standings)[waiting?.id ?? ""];
  const kept = useStore(drafts)[waiting?.id ?? ""] ?? null;
  const written: Draft | null =
    waiting && thread
      ? (thread.messages
          .filter((message) => message.created_at > waiting.created_at)
          .flatMap(({ id: message, steps }) =>
            steps.flatMap((step) => (step.draft ? [{ text: step.draft, thread: thread.id, message }] : [])),
          )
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
    if (waitingId && written && drafts.get()[waitingId]?.message !== written.message) {
      drafts.set({ ...drafts.get(), [waitingId]: written });
    }
  }, [waitingId, written]);

  const shown = wanted && standing !== "dismissed" && (draft !== null || standing === "drafting");

  return { asks: offered && ai === null, shown, draft, dismiss: () => waitingId && mark(waitingId, "dismissed") };
}
