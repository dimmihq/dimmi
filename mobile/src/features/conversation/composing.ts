/*
 * What the person is writing in each conversation: a reply and a note
 * side by side, and the files on the reply. It lives outside the screen,
 * so Operator's sheet and the saved replies can write into it, and it is
 * kept on the server as the person's draft.
 */
import { useQuery } from "@tanstack/react-query";
import { useEffect } from "react";

import { type Attachment, type Draft, deleteDraft, draftsQuery, saveDraft } from "@/lib/api/inbox";
import { queryClient } from "@/lib/query";
import { Store, useStore } from "@/lib/store";

export type Mode = "reply" | "note";

export interface PendingFile {
  key: string;
  name: string;
  attachment: Attachment | null;
}

export interface Composing {
  open: boolean;
  mode: Mode;
  reply: string;
  note: string;
  files: PendingFile[];
  /* What is on its way to the server, shown in the thread meanwhile. */
  sending: { mode: Mode; body: string } | null;
}

const blank: Composing = { open: false, mode: "reply", reply: "", note: "", files: [], sending: null };
const all = new Store<Record<string, Composing>>({});

export function composing(conversation: string): Composing {
  return all.get()[conversation] ?? blank;
}

export function useComposing(conversation: string): Composing {
  return useStore(all)[conversation] ?? blank;
}

export function compose(conversation: string, change: Partial<Composing>) {
  all.set({ ...all.get(), [conversation]: { ...composing(conversation), ...change } });
}

const saveDelay = 1000;
const saves = new Map<string, ReturnType<typeof setTimeout>>();

function cachedDraft(workspace: string, conversation: string, mode: Mode): Draft | undefined {
  return queryClient
    .getQueryData(draftsQuery(workspace).queryKey)
    ?.find((draft) => draft.conversation_id === conversation && draft.mode === mode);
}

function cacheDraft(workspace: string, conversation: string, mode: Mode, draft: Draft | null) {
  queryClient.setQueryData(draftsQuery(workspace).queryKey, (drafts) => {
    const others = (drafts ?? []).filter((d) => d.conversation_id !== conversation || d.mode !== mode);

    return draft ? [...others, draft] : others;
  });
}

async function save(workspace: string, conversation: string, mode: Mode) {
  const body = composing(conversation)[mode];
  const known = cachedDraft(workspace, conversation, mode);
  if (body.trim() === "") {
    if (known) {
      await deleteDraft(workspace, known.id);
      cacheDraft(workspace, conversation, mode, null);
    }
    return;
  }
  cacheDraft(workspace, conversation, mode, await saveDraft(workspace, conversation, mode, body));
}

/*
 * write changes the text being written and saves it once the person
 * pauses. A save that fails is dropped: the text stays here and the next
 * change saves again.
 */
export function write(workspace: string, conversation: string, mode: Mode, text: string) {
  compose(conversation, { [mode]: text });
  const key = `${conversation} ${mode}`;
  clearTimeout(saves.get(key));
  saves.set(
    key,
    setTimeout(() => {
      saves.delete(key);
      save(workspace, conversation, mode).catch(() => undefined);
    }, saveDelay),
  );
}

/*
 * insert adds text after what is already written.
 */
export function insert(workspace: string, conversation: string, text: string) {
  const { mode } = composing(conversation);
  const before = composing(conversation)[mode];
  compose(conversation, { open: true });
  write(workspace, conversation, mode, before.trim() === "" ? text : `${before.trimEnd()}\n\n${text}`);
}

/*
 * holdSaves stops a save from racing the send of the same text, and
 * dropDraft forgets the draft the send ended on the server.
 */
export function holdSaves(conversation: string, mode: Mode) {
  const key = `${conversation} ${mode}`;
  clearTimeout(saves.get(key));
  saves.delete(key);
}

export function dropDraft(workspace: string, conversation: string, mode: Mode) {
  cacheDraft(workspace, conversation, mode, null);
}

/*
 * useStoredDraft brings back what the person was writing here before, on
 * this phone or in the dashboard, unless they are already writing.
 */
export function useStoredDraft(workspace: string, conversation: string) {
  const { data: drafts } = useQuery(draftsQuery(workspace));

  useEffect(() => {
    for (const mode of ["reply", "note"] as const) {
      const stored = drafts?.find((draft) => draft.conversation_id === conversation && draft.mode === mode);
      const now = composing(conversation);
      if (stored && now[mode] === "" && now.sending === null && !saves.has(`${conversation} ${mode}`)) {
        compose(conversation, { [mode]: stored.body });
      }
    }
  }, [drafts, conversation]);
}
