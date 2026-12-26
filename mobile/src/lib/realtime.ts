/*
 * Live updates. One connection follows the channels of the workspace, the
 * person and the conversation on screen, and each broadcast updates the
 * cache: a new message goes straight into its thread, and anything else
 * marks what it touched stale and refetches what is on screen. The
 * connection closes while the app is in the background and catches up
 * when it returns.
 */
import type { InfiniteData, QueryKey } from "@tanstack/react-query";
import { Centrifuge, type PublicationContext, type SubscribedContext } from "centrifuge";
import { randomUUID } from "expo-crypto";
import { useEffect, useRef } from "react";
import { AppState, Platform } from "react-native";

import { authHeaders } from "./api/client";
import { inboxKeys, type Message } from "./api/inbox";
import { ticketKeys } from "./api/tickets";
import { workspaceKeys } from "./api/workspace";
import { withMessage } from "./messages";
import { queryClient } from "./query";
import { session } from "./session";
import { Store, useStore } from "./store";

export interface Envelope {
  id?: string;
  event: string;
  data: unknown;
  meta?: Record<string, string>;
}

/*
 * refetchWindow is how long broadcasts gather before the screens they
 * touched refetch, in milliseconds. A busy workspace sends many a second.
 */
const refetchWindow = 400;

const remembered = 300;
const mine = new Set<string>();

/*
 * nextMutation hands out an id for one of the app's own changes, so its
 * broadcast is recognized and left alone.
 */
export function nextMutation(): string {
  const id = randomUUID();
  mine.add(id);
  const oldest = mine.values().next().value;
  if (mine.size > remembered && oldest) {
    mine.delete(oldest);
  }

  return id;
}

const pending = new Map<string, QueryKey>();
function refetch(...keys: QueryKey[]) {
  const waiting = pending.size > 0;
  for (const key of keys) {
    pending.set(JSON.stringify(key), key);
  }
  if (waiting) {
    return;
  }
  setTimeout(() => {
    const due = [...pending.values()];
    pending.clear();
    for (const queryKey of due) {
      void queryClient.invalidateQueries({ queryKey });
    }
  }, refetchWindow);
}

/*
 * catchUp refetches everything realtime keeps current, after broadcasts
 * were missed.
 */
export function catchUp(workspace: string) {
  refetch(
    inboxKeys.lists(workspace),
    inboxKeys.conversations(workspace),
    inboxKeys.counts(workspace),
    ticketKeys.all(workspace),
    workspaceKeys.caller(workspace),
  );
}

function applyMessage(workspace: string, record: Partial<Message> & { id: string }) {
  if (!record.conversation_id || !record.created_at) {
    refetch(inboxKeys.conversations(workspace));
    return;
  }
  queryClient.setQueryData<InfiniteData<{ data: Message[] }>>(
    inboxKeys.messages(workspace, record.conversation_id),
    (cached) => cached && withMessage(cached, record as Message),
  );
}

/*
 * apply updates the cache for one broadcast.
 */
export function apply(workspace: string, { event, data, meta }: Envelope) {
  if (event.startsWith("operator.") || event.startsWith("call.") || event === "conversation.viewers_changed") {
    return;
  }
  const record = data as { id?: string; object?: string } | null;
  if (record?.object === "message" && record.id) {
    applyMessage(workspace, record as Message);
    return;
  }
  if (meta?.client_mutation_id && mine.has(meta.client_mutation_id)) {
    return;
  }
  if (event.startsWith("conversation_view.")) {
    refetch(inboxKeys.views(workspace));
  } else if (event.startsWith("ticket.")) {
    refetch(ticketKeys.all(workspace), inboxKeys.lists(workspace));
  } else if (event.startsWith("member.") || event === "user.updated") {
    refetch(workspaceKeys.members(workspace), workspaceKeys.caller(workspace), ["me"]);
  } else if (event === "draft.updated") {
    refetch(["workspace", workspace, "drafts"]);
  } else if (event === "workspace.updated") {
    refetch(["me"]);
  } else if (event.startsWith("conversation.")) {
    refetch(inboxKeys.lists(workspace), inboxKeys.counts(workspace));
    if (record?.id) {
      refetch(inboxKeys.conversation(workspace, record.id), ticketKeys.conversation(workspace, record.id));
    }
  }
}

/*
 * SignedSocket is a WebSocket that carries the session cookie, which the
 * phone doesn't add by itself. React Native's socket takes headers as a
 * third argument the web's type doesn't have.
 */
const NativeSocket = WebSocket as unknown as new (
  url: string,
  protocols?: string | string[],
  options?: object,
) => object;

class SignedSocket extends NativeSocket {
  constructor(url: string, protocols?: string | string[]) {
    super(url, protocols, { headers: authHeaders() });
  }
}

const connection = new Store<Centrifuge | null>(null);

let held = false;

/*
 * holdConnection keeps the connection while a call rings or goes on, also
 * with the app in the background.
 */
export function holdConnection(on: boolean) {
  held = on;
  if (on) {
    connection.get()?.connect();
  } else if (AppState.currentState === "background") {
    connection.get()?.disconnect();
  }
}

/*
 * useConnection keeps the realtime connection open while the person is
 * signed in and the app is in front.
 */
export function useConnection(server: string, signedIn: boolean) {
  useEffect(() => {
    if (!signedIn) {
      return;
    }
    const client = new Centrifuge(`${server.replace(/^http/, "ws")}/connection/websocket`, {
      name: "mobile",
      ...(Platform.OS === "web" ? {} : { websocket: SignedSocket }),
      minReconnectDelay: 500,
      maxReconnectDelay: 20_000,
    });
    client.on("error", () => undefined);
    client.connect();
    connection.set(client);

    const watch = AppState.addEventListener("change", (state) => {
      if (state === "active") {
        client.connect();
        const { workspace } = session.get();
        if (workspace) {
          catchUp(workspace);
        }
      } else if (state === "background" && !held) {
        client.disconnect();
      }
    });

    return () => {
      watch.remove();
      connection.set(null);
      client.disconnect();
    };
  }, [server, signedIn]);
}

/*
 * useChannel follows a channel while the screen shows. Screens that share
 * a channel share its subscription.
 */
export function useChannel(channel: string | null, onEnvelope: (envelope: Envelope) => void, onMissed?: () => void) {
  const client = useStore(connection);
  const latest = useRef({ onEnvelope, onMissed });
  useEffect(() => {
    latest.current = { onEnvelope, onMissed };
  });

  useEffect(() => {
    if (!client || !channel) {
      return;
    }
    const existing = client.getSubscription(channel);
    const sub = existing ?? client.newSubscription(channel);
    const publication = (ctx: PublicationContext) => latest.current.onEnvelope(ctx.data as Envelope);
    const subscribed = (ctx: SubscribedContext) => {
      if (ctx.wasRecovering && !ctx.recovered) {
        latest.current.onMissed?.();
      }
    };
    sub.on("publication", publication);
    sub.on("subscribed", subscribed);
    sub.on("error", () => undefined);
    sub.subscribe();

    return () => {
      sub.removeListener("publication", publication);
      sub.removeListener("subscribed", subscribed);
      if (sub.listeners("publication").length === 0) {
        sub.unsubscribe();
        client.removeSubscription(sub);
      }
    };
  }, [client, channel]);
}
