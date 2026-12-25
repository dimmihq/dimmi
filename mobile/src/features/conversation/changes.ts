/*
 * What a teammate does to a conversation from a list, its details or its
 * thread. The change shows at once; one the server refuses is put back,
 * with the reason.
 */
import type { InfiniteData } from "@tanstack/react-query";
import { messageOf } from "@/lib/api/client";
import { type Changes, type Conversation, inboxKeys, type ListFilter, updateConversation } from "@/lib/api/inbox";
import { queryClient } from "@/lib/query";
import { nextMutation } from "@/lib/realtime";
import { showToast } from "@/lib/toast";

type Lists = InfiniteData<{ data: Conversation[] }>;

/*
 * show writes the change into every list and the open conversation. A
 * list of another status no longer holds the conversation.
 */
function show(workspace: string, id: string, shown: Partial<Conversation>) {
  for (const [key, cached] of queryClient.getQueriesData<Lists>({ queryKey: inboxKeys.lists(workspace) })) {
    const { status } = key[3] as ListFilter;
    const leaves = shown.status !== undefined && status !== "any" && status !== shown.status;
    queryClient.setQueryData<Lists>(
      key,
      () =>
        cached && {
          ...cached,
          pages: cached.pages.map((page) => ({
            ...page,
            data: leaves
              ? page.data.filter((row) => row.id !== id)
              : page.data.map((row) => (row.id === id ? { ...row, ...shown } : row)),
          })),
        },
    );
  }
  queryClient.setQueryData<Conversation>(
    inboxKeys.conversation(workspace, id),
    (cached) => cached && { ...cached, ...shown },
  );
}

/*
 * change makes the change and returns whether the server took it.
 */
export async function change(workspace: string, id: string, changes: Changes, shown: Partial<Conversation>) {
  await queryClient.cancelQueries({ queryKey: inboxKeys.lists(workspace) });
  show(workspace, id, shown);
  try {
    await updateConversation({ workspace, mutation: nextMutation() }, id, changes);

    return true;
  } catch (error) {
    showToast(messageOf(error));

    return false;
  } finally {
    void queryClient.invalidateQueries({ queryKey: inboxKeys.lists(workspace) });
    void queryClient.invalidateQueries({ queryKey: inboxKeys.conversation(workspace, id) });
    void queryClient.invalidateQueries({ queryKey: inboxKeys.counts(workspace) });
  }
}

/*
 * undoOf is the change that puts a conversation's status back.
 */
function undoOf(before: Conversation): Changes {
  return before.status === "snoozed" && before.snoozed_until
    ? { status: "snoozed", snoozed_until: before.snoozed_until }
    : { status: before.status === "closed" ? "closed" : "open" };
}

/*
 * changeStatus closes, reopens, snoozes or wakes a conversation, says so,
 * and offers to undo it.
 */
export async function changeStatus(workspace: string, before: Conversation, changes: Changes, words: string) {
  const status = changes.status ?? before.status;
  if (await change(workspace, before.id, changes, { status })) {
    showToast(words, () => void change(workspace, before.id, undoOf(before), { status: before.status }));
  }
}

export function closeOrReopen(workspace: string, conversation: Conversation) {
  return conversation.status === "closed"
    ? changeStatus(workspace, conversation, { status: "open" }, "Reopened")
    : changeStatus(workspace, conversation, { status: "closed" }, "Closed");
}

export function wake(workspace: string, conversation: Conversation) {
  return changeStatus(workspace, conversation, { status: "open" }, "Back in the inbox");
}

export function snoozeUntilTomorrow(workspace: string, conversation: Conversation) {
  return changeStatus(
    workspace,
    conversation,
    { status: "snoozed", snooze_preset: "tomorrow" },
    "Snoozed until tomorrow",
  );
}
