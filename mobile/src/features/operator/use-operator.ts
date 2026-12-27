/*
 * useOperator runs the person's thread with Operator, about a
 * conversation or the whole workspace. The question shows at once, the
 * answer grows as it streams, and when the request ends the thread is
 * read again with the stored answer and any changes it proposed.
 */
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";

import { ApiError, messageOf } from "@/lib/api/client";
import { inboxKeys } from "@/lib/api/inbox";
import {
  askOperator,
  briefConversation,
  type Decision,
  decideChangeset,
  type OperatorStep,
  openThread,
  operatorKeys,
  operatorThreadQuery,
} from "@/lib/api/operator";
import { ticketKeys } from "@/lib/api/tickets";
import { callerQuery } from "@/lib/api/workspace";
import { useChannel } from "@/lib/realtime";
import { useSession } from "@/lib/session";

export interface Live {
  question: string | null;
  text: string;
  steps: OperatorStep[];
}

export function useOperator(workspace: string, conversation: string | null, shown = true) {
  const client = useQueryClient();
  const allowed = useSession().ai === true;
  const key = operatorKeys.thread(workspace, conversation);
  const { data: thread, error } = useQuery({
    ...operatorThreadQuery(workspace, conversation),
    enabled: shown && allowed,
  });
  const { data: caller } = useQuery(callerQuery(workspace));
  const [live, setLive] = useState<Live | null>(null);
  const [failure, setFailure] = useState<string | null>(null);
  const running = useRef<AbortController | null>(null);

  useChannel(caller ? `member:${caller.id}` : null, ({ event, data }) => {
    const streamed = data as { thread_id?: string; text?: string; step?: OperatorStep } | null;
    if (!thread || streamed?.thread_id !== thread.id) {
      return;
    }
    if (event === "operator.delta") {
      setLive((now) => now && { ...now, text: now.text + (streamed.text ?? "") });
    } else if (event === "operator.step" && streamed.step) {
      const { step } = streamed;
      setLive((now) => now && { ...now, text: "", steps: [...now.steps, step] });
    } else if (event === "operator.answered" && !running.current) {
      void client.invalidateQueries({ queryKey: key });
    }
  });
  useEffect(() => () => running.current?.abort(), []);

  const run = async (question: string | null, call: (signal: AbortSignal) => Promise<unknown>) => {
    if (running.current) {
      return;
    }
    const controller = new AbortController();
    running.current = controller;
    setFailure(null);
    setLive({ question, text: "", steps: [] });
    try {
      await call(controller.signal);
    } catch (problem) {
      if (!controller.signal.aborted) {
        setFailure(
          problem instanceof ApiError ? problem.message : "Operator could not answer just now. Try again in a moment.",
        );
      }
    }
    await client.invalidateQueries({ queryKey: key });
    running.current = null;
    setLive(null);
  };

  return {
    allowed,
    thread,
    live,
    failure: failure ?? (error ? messageOf(error) : null),
    ready: allowed && thread !== undefined,
    ask: (question: string) =>
      thread && void run(question, (signal) => askOperator(workspace, thread.id, question, conversation, signal)),
    brief: () =>
      thread &&
      conversation &&
      void run("Brief me", (signal) => briefConversation(workspace, conversation, thread.id, signal)),
    stop: () => running.current?.abort(),
    fresh: async () => {
      running.current?.abort();
      setFailure(null);
      client.setQueryData(key, await openThread(workspace, conversation, true));
    },
    decide: async (id: string, decision: Decision) => {
      await decideChangeset(workspace, id, decision);
      await client.invalidateQueries({ queryKey: key });
      void client.invalidateQueries({ queryKey: inboxKeys.lists(workspace) });
      void client.invalidateQueries({ queryKey: inboxKeys.conversations(workspace) });
      void client.invalidateQueries({ queryKey: ticketKeys.all(workspace) });
    },
  };
}

export type Operator = ReturnType<typeof useOperator>;
