/*
 * Sending what the person wrote. The text leaves the composer at once and
 * shows in the thread as on its way; if the server refuses it, it comes
 * back to the composer with the reason.
 */
import type { InfiniteData } from "@tanstack/react-query";
import * as Haptics from "expo-haptics";

import { messageOf } from "@/lib/api/client";
import { addNote, inboxKeys, type Message, reply, retryDelivery, takeBack } from "@/lib/api/inbox";
import { withMessage, withoutMessage } from "@/lib/messages";
import { queryClient } from "@/lib/query";
import { nextMutation } from "@/lib/realtime";
import { showToast } from "@/lib/toast";
import { compose, composing, dropDraft, holdSaves, write } from "./composing";

type Pages = InfiniteData<{ data: Message[] }>;

function patch(workspace: string, conversation: string, apply: (pages: Pages) => Pages) {
  queryClient.setQueryData<Pages>(inboxKeys.messages(workspace, conversation), (cached) => cached && apply(cached));
}

function refresh(workspace: string, conversation: string) {
  void queryClient.invalidateQueries({ queryKey: inboxKeys.lists(workspace) });
  void queryClient.invalidateQueries({ queryKey: inboxKeys.counts(workspace) });
  void queryClient.invalidateQueries({ queryKey: inboxKeys.conversation(workspace, conversation) });
}

/*
 * canSend reports whether there is something to send and every file on it
 * has arrived.
 */
export function canSend({ mode, reply: words, note, files, sending }: ReturnType<typeof composing>): boolean {
  if (sending) {
    return false;
  }
  if (mode === "note") {
    return note.trim() !== "";
  }

  return files.every((file) => file.attachment) && (words.trim() !== "" || files.length > 0);
}

export async function sendComposed(workspace: string, conversation: string) {
  const before = composing(conversation);
  if (!canSend(before)) {
    return;
  }
  const { mode, files } = before;
  const body = before[mode].trim();
  holdSaves(conversation, mode);
  compose(conversation, {
    [mode]: "",
    ...(mode === "reply" ? { files: [] } : {}),
    open: false,
    mode: "reply",
    sending: { mode, body },
  });
  void Haptics.impactAsync(Haptics.ImpactFeedbackStyle.Light).catch(() => undefined);
  const to = { workspace, mutation: nextMutation() };
  try {
    const sent =
      mode === "note"
        ? await addNote(to, conversation, body)
        : await reply(
            to,
            conversation,
            body,
            files.flatMap((file) => (file.attachment ? [file.attachment.id] : [])),
          );
    dropDraft(workspace, conversation, mode);
    patch(workspace, conversation, (pages) => withMessage(pages, sent));
    compose(conversation, { sending: null });
    refresh(workspace, conversation);
  } catch (error) {
    compose(conversation, { sending: null, open: true, mode, ...(mode === "reply" ? { files } : {}) });
    write(workspace, conversation, mode, body);
    showToast(messageOf(error));
  }
}

/*
 * undoSend takes back a reply that has not left yet and puts its text in
 * the composer again.
 */
export async function undoSend(workspace: string, message: Message) {
  const conversation = message.conversation_id;
  try {
    const { body } = await takeBack({ workspace, mutation: nextMutation() }, conversation, message.id);
    patch(workspace, conversation, (pages) => withoutMessage(pages, message.id));
    compose(conversation, { open: true, mode: "reply" });
    write(workspace, conversation, "reply", body);
    refresh(workspace, conversation);
  } catch (error) {
    showToast(messageOf(error));
  }
}

export async function sendAgain(workspace: string, message: Message) {
  try {
    const sent = await retryDelivery({ workspace, mutation: nextMutation() }, message.conversation_id, message.id);
    patch(workspace, message.conversation_id, (pages) => withMessage(pages, sent));
  } catch (error) {
    showToast(messageOf(error));
  }
}
