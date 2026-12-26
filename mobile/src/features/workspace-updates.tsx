import { useQuery } from "@tanstack/react-query";
import { useEffect } from "react";

import { hearCalls, leaveCalls } from "@/features/calls/desk";
import { meQuery } from "@/lib/api/auth";
import { callerQuery } from "@/lib/api/workspace";
import { useIncomingLink } from "@/lib/incoming-link";
import { usePush } from "@/lib/push/push";
import { apply, catchUp, type Envelope, useChannel } from "@/lib/realtime";
import { chooseWorkspace } from "@/lib/session";

/*
 * WorkspaceUpdates follows what happens in the workspace for as long as
 * the person works in it. Someone who sees every conversation hears about
 * them on one channel; anyone else on their own. It also lets go of a
 * workspace the person is no longer in.
 */
export function WorkspaceUpdates({ workspace }: { workspace: string }) {
  const { data: caller } = useQuery(callerQuery(workspace));
  const { data: me } = useQuery(meQuery);
  const on = (envelope: Envelope) => apply(workspace, envelope);
  const missed = () => catchUp(workspace);

  useChannel(`workspace:${workspace}`, on, missed);
  useChannel(
    caller ? `member:${caller.id}` : null,
    (envelope) => {
      hearCalls(workspace, envelope);
      on(envelope);
    },
    missed,
  );
  useEffect(() => () => leaveCalls(workspace), [workspace]);
  usePush();
  useIncomingLink();
  useChannel(caller?.conversation_access === "all" ? `workspace_conversations:${workspace}` : null, on, missed);

  useEffect(() => {
    if (me && !me.workspaces.some((w) => w.id === workspace)) {
      chooseWorkspace(null);
    }
  }, [me, workspace]);

  return null;
}
