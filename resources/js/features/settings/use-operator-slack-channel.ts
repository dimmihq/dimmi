/*
 * The Slack channel where Operator answers the whole team, as the
 * Operator settings page holds it: the saved one and a pick not saved
 * yet. Picking the saved one again drops the change; saving has the app
 * join the picked channel.
 */
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { type OperatorSlackChannel, operatorSlackChannelQuery, setOperatorSlackChannel } from "@/lib/api/operator";

/*
 * ChannelPick is a channel on a Slack installation, or null for none.
 */
export type ChannelPick = { integration_id: string; channel_id: string } | null;

export const noChannel = "none";

/*
 * channelKey is a pick as a picker's option key.
 */
export function channelKey(pick: ChannelPick): string {
  return pick ? `${pick.integration_id}/${pick.channel_id}` : noChannel;
}

/*
 * pickOf is the saved channel as a pick.
 */
export function pickOf(saved: OperatorSlackChannel | undefined): ChannelPick {
  return saved?.integration_id && saved.channel_id
    ? { integration_id: saved.integration_id, channel_id: saved.channel_id }
    : null;
}

export function useSlackChannelDraft(workspace: string) {
  const client = useQueryClient();
  const query = operatorSlackChannelQuery(workspace);
  const { data: saved } = useQuery({ ...query, enabled: workspace !== "" });
  const [pending, setPending] = useState<ChannelPick | undefined>(undefined);
  const save = useMutation({
    mutationFn: async () => {
      await setOperatorSlackChannel(workspace, pending ?? null);
    },
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: query.queryKey });
      setPending(undefined);
    },
  });

  return {
    saved,
    shown: pending === undefined ? pickOf(saved) : pending,
    dirty: pending !== undefined,
    save,
    change: (next: ChannelPick) => setPending(channelKey(next) === channelKey(pickOf(saved)) ? undefined : next),
    discard: () => setPending(undefined),
  };
}

export type SlackChannelDraft = ReturnType<typeof useSlackChannelDraft>;
