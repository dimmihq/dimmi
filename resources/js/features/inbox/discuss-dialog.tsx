/*
 * Discussing the open conversation with the team in Slack. The teammate
 * picks one of the workspace's internal Slack channels and may add a
 * message; dimmi posts the conversation's card there and opens a thread
 * under it, whose replies come back as notes.
 */
import { RiSlackFill } from "@remixicon/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { AlertDialog } from "@/components/base/modal/modal";
import { Select, SelectItem } from "@/components/base/select/select";
import { Textarea } from "@/components/base/textarea/textarea";
import { toast } from "@/components/base/toast/toast";
import type { Conversation } from "@/lib/api/inbox";
import { slackDiscussionRoomsQuery, slackDiscussionsQuery, startSlackDiscussion } from "@/lib/api/slack-discussions";

const messageLimit = 4000;

export function DiscussDialog({
  workspace,
  conversation,
  isOpen,
  onOpenChange,
}: {
  workspace: string;
  conversation: Conversation;
  isOpen: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const client = useQueryClient();
  const { data: rooms = [] } = useQuery(slackDiscussionRoomsQuery(workspace));
  const [room, setRoom] = useState<string | null>(null);
  const [message, setMessage] = useState("");
  const [failure, setFailure] = useState<string | null>(null);
  const picked = room ?? (rooms.length === 1 ? (rooms[0]?.id ?? null) : null);

  const reset = () => {
    setRoom(null);
    setMessage("");
    setFailure(null);
  };

  const start = async () => {
    if (!picked) {
      return;
    }
    setFailure(null);
    const text = message.trim();
    try {
      const started = await startSlackDiscussion(workspace, conversation.id, {
        room_id: picked,
        ...(text ? { message: text } : {}),
      });
      toast.success(`Discussion started in ${started.channel_name}`);
    } catch (error) {
      setFailure(error instanceof Error ? error.message : "The discussion could not be started.");
      throw error;
    }
    reset();
    void client.invalidateQueries({ queryKey: slackDiscussionsQuery(workspace, conversation.id).queryKey });
  };

  return (
    <AlertDialog
      isOpen={isOpen}
      onOpenChange={(open) => {
        onOpenChange(open);
        if (!open) {
          reset();
        }
      }}
      isDismissable
      variant="default"
      icon={RiSlackFill}
      size="md"
      title="Discuss in Slack"
      description="Posts this conversation in a team channel. Replies in its thread become notes here."
      confirmLabel="Start discussion"
      pendingLabel="Starting…"
      isConfirmDisabled={!picked}
      onConfirm={start}
    >
      <div className="flex flex-col gap-4">
        <Select
          label="Channel"
          placeholder="Pick a channel"
          selectedKey={picked}
          onSelectionChange={(next) => setRoom(next === null ? null : String(next))}
        >
          {rooms.map((r) => (
            <SelectItem key={r.id} id={r.id} textValue={r.name}>
              {r.name}
            </SelectItem>
          ))}
        </Select>
        <Textarea
          label="Message"
          placeholder="What should the team look at? (optional)"
          value={message}
          onChange={setMessage}
          maxLength={messageLimit}
          rows={3}
        />
        {failure ? <p className="text-body-2-regular text-text-error-primary">{failure}</p> : null}
      </div>
    </AlertDialog>
  );
}
