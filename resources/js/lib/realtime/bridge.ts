/*
 * Turns what the realtime server broadcasts into changes of the query
 * cache, so every screen showing the data updates without a refetch
 * where it can, and refetches only what a broadcast cannot settle.
 *
 * A broadcast is applied once per channel: replay after a reconnect and
 * the live copy share an id. One event reaches several channels under
 * that same id, such as a new message on its conversation's timeline
 * and in the lists, and the server delivers channels in no set order,
 * so each channel keeps its own copy. The screen that made a change
 * already shows it, so a broadcast carrying one of its own client
 * mutation ids is dropped. A broadcast too large to send carries only a
 * reference, and the screens that show it refetch. What a broadcast
 * patches while its fetch is in flight is fetched again, since that
 * fetch may have read before the change. Who views a conversation
 * patches the rows that show it and nothing else. Operator's own stream
 * belongs to the chat that asked and changes nothing cached here, and a
 * ringing call belongs to the card that shows it.
 */
import type { QueryClient, QueryKey } from "@tanstack/react-query";

import { appendRecord, type Identified, upsertRecord } from "./cache";
import { realtimeKeys } from "./keys";

/*
 * refetchWindow is how long broadcasts gather before the screens they
 * touched refetch, in milliseconds.
 */
const refetchWindow = 400;

/*
 * Envelope is one broadcast as the server sends it.
 */
export interface Envelope {
  id?: string;
  event: string;
  server_time: string;
  data: unknown;
  meta?: Record<string, string>;
}

interface ObjectRecord extends Identified {
  object: string;
  conversation_id?: string;
}

const seenLimit = 500;

/*
 * listNamespaces are the channels a change to a conversation list
 * arrives on: the shared one for those who see everything, a person's
 * own for everybody else.
 */
const listNamespaces = new Set(["workspace_conversations", "member"]);

/*
 * MutationIds hands out ids for a screen's own changes, sent in the
 * Dimmi-Client-Mutation-Id header, and recognizes them when they come
 * back in a broadcast.
 */
export class MutationIds {
  private readonly own = new Set<string>();

  next(): string {
    const id = crypto.randomUUID();
    this.own.add(id);
    if (this.own.size > seenLimit) {
      const oldest = this.own.values().next().value;
      if (oldest !== undefined) {
        this.own.delete(oldest);
      }
    }
    return id;
  }

  isOwn(id: string | undefined): boolean {
    return id !== undefined && this.own.has(id);
  }
}

function isObjectRecord(value: unknown): value is ObjectRecord {
  return (
    typeof value === "object" &&
    value !== null &&
    typeof (value as ObjectRecord).id === "string" &&
    typeof (value as ObjectRecord).object === "string"
  );
}

/*
 * isViewers reports whether the data says who views a conversation.
 */
function isViewers(value: unknown): value is Identified & { viewers: unknown[] } {
  return (
    typeof value === "object" &&
    value !== null &&
    typeof (value as Identified).id === "string" &&
    Array.isArray((value as { viewers?: unknown }).viewers)
  );
}

/*
 * isReference reports whether the broadcast carries only a reference to
 * a record too large to send.
 */
function isReference(record: ObjectRecord): boolean {
  return Object.keys(record).every((key) => key === "id" || key === "object" || key === "updated_at");
}

/*
 * Bridge applies broadcasts to one query client.
 */
export class Bridge {
  private readonly seen = new Set<string>();
  readonly mutations = new MutationIds();

  private readonly pending = new Map<string, QueryKey>();
  private readonly overtaken = new Set<string>();
  private timer: ReturnType<typeof setTimeout> | undefined;

  constructor(private readonly client: QueryClient) {}

  /*
   * apply changes the cache for one broadcast on a channel of the
   * workspace, and reports whether it was applied.
   */
  apply(workspace: string, channel: string, envelope: Envelope): boolean {
    if (
      envelope.event.startsWith("operator.") ||
      envelope.event.startsWith("call.") ||
      this.duplicate(channel, envelope.id) ||
      this.mutations.isOwn(envelope.meta?.client_mutation_id)
    ) {
      return false;
    }

    const [namespace] = channel.split(":");

    if (envelope.event === "conversation.viewers_changed" && isViewers(envelope.data)) {
      this.patchLists(workspace, envelope.data, false);
    } else if (envelope.event === "inbox_preferences.updated") {
      this.refetch(realtimeKeys.preferences(workspace), realtimeKeys.counts(workspace));
    } else if (envelope.event === "draft.updated") {
      this.refetch(realtimeKeys.drafts(workspace));
    } else if (envelope.event.startsWith("conversation_view.")) {
      this.refetch(realtimeKeys.views(workspace), realtimeKeys.counts(workspace));
    } else if (envelope.event === "workspace.updated") {
      void this.client.invalidateQueries({ queryKey: realtimeKeys.workspace(workspace), exact: true });
      this.refetch(realtimeKeys.me());
    } else if (envelope.event.startsWith("member.")) {
      this.refetch(realtimeKeys.members(workspace), realtimeKeys.caller(workspace));
    } else if (envelope.event === "notification.created" || envelope.event === "notifications.read") {
      this.refetch(realtimeKeys.notifications(workspace));
    } else if (envelope.event === "conversation.hidden") {
      this.hide(workspace, envelope.data);
    } else if (envelope.event === "user.updated") {
      this.refetch(realtimeKeys.members(workspace), realtimeKeys.caller(workspace), realtimeKeys.me());
    } else if (isObjectRecord(envelope.data)) {
      this.applyRecord(workspace, namespace, envelope.event, envelope.data);
    } else if (namespace === "member") {
      this.refetch(realtimeKeys.counts(workspace));
    }

    return true;
  }

  /*
   * resync refetches everything realtime keeps current in the
   * workspace, after the server said it could not replay what a screen
   * missed.
   */
  resync(workspace: string) {
    this.refetch(
      realtimeKeys.conversations(workspace),
      ["workspace", workspace, "conversation"],
      realtimeKeys.counts(workspace),
      realtimeKeys.notifications(workspace),
    );
  }

  /*
   * hide drops a conversation the person can no longer see: fetching
   * it again finds nothing, which an open screen shows as no access,
   * and the lists and counts no longer hold it.
   */
  private hide(workspace: string, data: unknown) {
    const id = (data as { id?: unknown } | null)?.id;
    if (typeof id === "string") {
      this.refetch(realtimeKeys.conversation(workspace, id));
    }
    this.refetch(realtimeKeys.conversations(workspace), realtimeKeys.counts(workspace));
  }

  private applyRecord(workspace: string, namespace: string, event: string, record: ObjectRecord) {
    if (record.object === "message") {
      this.applyMessage(workspace, event, record);
      return;
    }

    if (record.object !== "conversation") {
      return;
    }

    if (event === "conversation.rated") {
      this.refetch(
        [...realtimeKeys.conversation(workspace, record.id), "ratings"],
        realtimeKeys.messages(workspace, record.id),
      );
    }

    if (event === "conversation.attribute_changed" || event === "conversation.ai_attribute_changed") {
      this.refetch(realtimeKeys.aiAttributes(workspace, record.id), realtimeKeys.messages(workspace, record.id));
    }

    if (isReference(record)) {
      this.refetch(realtimeKeys.conversation(workspace, record.id), realtimeKeys.conversations(workspace));
      return;
    }

    this.patch(realtimeKeys.conversation(workspace, record.id), record);
    if (listNamespaces.has(namespace)) {
      this.patchLists(workspace, record);
      this.refetch(realtimeKeys.counts(workspace));
    }
  }

  private applyMessage(workspace: string, event: string, record: ObjectRecord) {
    const conversation = record.conversation_id;
    if (!conversation || isReference(record)) {
      this.refetch(["workspace", workspace, "conversation"]);
      return;
    }

    const key = realtimeKeys.messages(workspace, conversation);
    const cached = this.client.getQueryData(key);
    if (cached === undefined) {
      this.refetchIfFetching(key);
      return;
    }

    const patched = upsertRecord(cached, record);
    if (patched.found) {
      this.write(key, patched.data);
      return;
    }

    const appended = event === "message.created" ? appendRecord(cached, record) : patched;
    if (appended.found) {
      this.write(key, appended.data);
      return;
    }

    this.refetch(key);
  }

  /*
   * patchLists replaces the row in every cached list that has it, and
   * refetches the lists that do not, since the change may move the
   * conversation into them.
   */
  private patchLists(workspace: string, record: Identified, refetchMissing = true) {
    for (const [key, cached] of this.client.getQueriesData({ queryKey: realtimeKeys.conversations(workspace) })) {
      const patched = upsertRecord(cached, record);
      if (patched.found) {
        this.write(key, patched.data);
      } else if (refetchMissing) {
        this.refetch(key);
      }
    }
  }

  private patch(key: QueryKey, record: ObjectRecord) {
    const cached = this.client.getQueryData(key);
    if (cached === undefined) {
      this.refetchIfFetching(key);
      return;
    }

    const patched = upsertRecord(cached, record);
    if (patched.found) {
      this.write(key, patched.data);
    }
  }

  /*
   * write puts what a broadcast carried into a cached query. A fetch
   * still in flight may have read before the change, and its answer
   * replaces what is written here, so the query is fetched again.
   */
  private write(key: QueryKey, data: unknown) {
    this.client.setQueryData(key, data);
    this.refetchIfFetching(key);
  }

  /*
   * refetchIfFetching refetches the query once the burst settles when a
   * fetch of it is in flight, even if that fetch has landed by then.
   */
  private refetchIfFetching(key: QueryKey) {
    if (this.client.getQueryState(key)?.fetchStatus === "fetching") {
      this.overtaken.add(JSON.stringify(key));
      this.refetch(key);
    }
  }

  /*
   * refetch marks the queries stale at once, so nothing reads them as
   * current, and refetches the ones on screen once the burst settles: a
   * busy workspace sends many broadcasts a second, and refetching for
   * each would spend the person's API rate limit in moments.
   */
  private refetch(...keys: QueryKey[]) {
    for (const queryKey of keys) {
      void this.client.invalidateQueries({ queryKey, refetchType: "none" });
      this.pending.set(JSON.stringify(queryKey), queryKey);
    }
    if (this.timer === undefined) {
      this.timer = setTimeout(() => this.flush(), refetchWindow);
    }
  }

  private flush() {
    this.timer = undefined;
    const keys = [...this.pending.entries()];
    const overtaken = new Set(this.overtaken);
    this.pending.clear();
    this.overtaken.clear();
    for (const [id, queryKey] of keys) {
      void this.client.refetchQueries({ queryKey, type: "active", stale: overtaken.has(id) ? undefined : true });
    }
  }

  /*
   * duplicate reports whether the channel already brought the broadcast.
   */
  private duplicate(channel: string, id: string | undefined): boolean {
    if (id === undefined) {
      return false;
    }
    const key = `${channel} ${id}`;
    if (this.seen.has(key)) {
      return true;
    }
    this.seen.add(key);
    if (this.seen.size > seenLimit) {
      const oldest = this.seen.values().next().value;
      if (oldest !== undefined) {
        this.seen.delete(oldest);
      }
    }
    return false;
  }
}
