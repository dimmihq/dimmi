/*
 * Discussing a conversation with the team in Slack: the internal Slack
 * channels a discussion may start in, the conversation's discussions,
 * and starting one. Replies in the Slack thread come back as notes.
 */
import { queryOptions } from "@tanstack/react-query";

import { request } from "./client";

export interface SlackDiscussionRoom {
  object: "slack_discussion_room";
  id: string;
  channel_id: string;
  name: string;
  external_id: string;
}

export interface SlackDiscussion {
  object: "slack_discussion";
  channel_name: string;
  external_channel: string;
  url: string;
  started_at: string;
}

export function slackDiscussionRoomsQuery(workspace: string) {
  return queryOptions({
    queryKey: ["workspace", workspace, "slack", "discussion-rooms"],
    queryFn: () => request<SlackDiscussionRoom[]>("GET", "/channels/slack/discussion-rooms", undefined, { workspace }),
    staleTime: 60_000,
  });
}

export function slackDiscussionsQuery(workspace: string, conversation: string) {
  return queryOptions({
    queryKey: ["workspace", workspace, "conversations", conversation, "slack-discussions"],
    queryFn: () =>
      request<SlackDiscussion[]>(
        "GET",
        `/conversations/${encodeURIComponent(conversation)}/slack-discussions`,
        undefined,
        { workspace },
      ),
  });
}

/*
 * startSlackDiscussion posts the conversation's card in the room and
 * opens a thread under it.
 */
export function startSlackDiscussion(
  workspace: string,
  conversation: string,
  body: { room_id: string; message?: string },
): Promise<SlackDiscussion> {
  return request<SlackDiscussion>(
    "POST",
    `/conversations/${encodeURIComponent(conversation)}/slack-discussions`,
    body,
    { workspace },
  );
}
