/*
 * One Slack channel's settings: who counts as the customer there, how
 * the agent answers, where new conversations are posted for the team
 * and when an automatic reply goes out. Which messages become
 * conversations, and which conversation each joins, the model decides
 * on its own. A team-only channel never opens conversations, so the
 * rest steps aside. Saving sends only what changed.
 */
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useId, useState } from "react";
import { SlackChannelComboBox } from "@/components/application/slack-channel-combobox/slack-channel-combobox";
import { Button } from "@/components/base/buttons/button";
import { Label } from "@/components/base/input/label";
import { Modal, ModalBody, ModalFooter, ModalHeader } from "@/components/base/modal/modal";
import { NumberField } from "@/components/base/number-field/number-field";
import { RadioGroup } from "@/components/base/radio/radio";
import { RadioCard } from "@/components/base/radio/radio-card";
import { Switch } from "@/components/base/switch/switch";
import { Textarea } from "@/components/base/textarea/textarea";
import { toast } from "@/components/base/toast/toast";
import { type SlackRoom, slackRoomsQuery, updateSlackRoom } from "@/lib/api/integrations";

import { agentModes, defaultAutoReply, draftOf, type RoomDraft, roomChange, roomModes } from "../integrations";

/*
 * OptionCards picks one of a few options, each card saying what it
 * means.
 */
function OptionCards<T extends string>({
  label,
  options,
  value,
  disabled,
  onChange,
}: {
  label: string;
  options: { id: T; label: string; detail: string }[];
  value: T;
  disabled: boolean;
  onChange: (value: T) => void;
}) {
  return (
    <RadioGroup
      aria-label={label}
      value={value}
      isDisabled={disabled}
      onChange={(next) => onChange(next as T)}
      className="flex flex-col gap-2"
    >
      <Label>{label}</Label>
      {options.map((option) => (
        <RadioCard key={option.id} value={option.id} title={option.label} description={option.detail} />
      ))}
    </RadioGroup>
  );
}

/*
 * Toggle is a setting turned on or off, with what it does beside it.
 */
function Toggle({
  label,
  detail,
  on,
  disabled,
  onChange,
}: {
  label: string;
  detail: string;
  on: boolean;
  disabled: boolean;
  onChange: (on: boolean) => void;
}) {
  return (
    <div className="flex items-start justify-between gap-4">
      <div className="flex min-w-0 flex-col">
        <span className="text-body-medium text-text-primary">{label}</span>
        <span className="text-body-2-regular text-text-tertiary">{detail}</span>
      </div>
      <Switch aria-label={label} size="sm" isSelected={on} isDisabled={disabled} onChange={onChange} />
    </div>
  );
}

/*
 * TriageSelect picks the team channel new conversations are posted to,
 * from the connection's other channels the app is still in.
 */
function TriageSelect({
  room,
  rooms,
  value,
  disabled,
  onChange,
}: {
  room: SlackRoom;
  rooms: SlackRoom[];
  value: string | null;
  disabled: boolean;
  onChange: (value: string | null) => void;
}) {
  const choices = rooms.filter((other) => other.id !== room.id && other.status !== "removed");

  return (
    <div className="flex flex-col gap-1">
      <SlackChannelComboBox
        label="Post new conversations to"
        isDisabled={disabled}
        channels={choices.map((other) => ({ id: other.external_id, name: other.name }))}
        loading={false}
        value={value}
        noneLabel="Nowhere"
        onChange={onChange}
      />
      <p className="text-body-2-regular text-text-tertiary">
        A team channel where each new conversation is posted once, so someone can take it.
      </p>
    </div>
  );
}

/*
 * ReplyFields are the automatic reply sent when nobody answers in time:
 * what it says and how long it waits.
 */
function ReplyFields({
  draft,
  disabled,
  set,
}: {
  draft: RoomDraft;
  disabled: boolean;
  set: (change: Partial<RoomDraft>) => void;
}) {
  const on = draft.auto_reply_after_seconds !== null;

  return (
    <>
      <Toggle
        label="Automatic reply"
        detail="Tell the customer the team has seen their message when nobody answers in time."
        on={on}
        disabled={disabled}
        onChange={(next) => set({ auto_reply_after_seconds: next ? 300 : null })}
      />
      {on ? (
        <>
          <Textarea
            label="Reply"
            hint="Posted in the customer's thread. Leave it empty to use the default."
            placeholder={defaultAutoReply}
            rows={3}
            autoResize
            maxLength={1000}
            isDisabled={disabled}
            value={draft.auto_reply_message}
            onChange={(auto_reply_message) => set({ auto_reply_message })}
          />
          <NumberField
            label="Send it after (seconds)"
            hint="Up to 900. A reply from anyone first cancels it."
            minValue={0}
            maxValue={900}
            isDisabled={disabled}
            value={draft.auto_reply_after_seconds ?? 300}
            onChange={(seconds) => set({ auto_reply_after_seconds: Number.isNaN(seconds) ? 300 : seconds })}
          />
        </>
      ) : null}
    </>
  );
}

/*
 * CustomerFields are the settings of a channel that opens
 * conversations.
 */
function CustomerFields({
  room,
  rooms,
  draft,
  disabled,
  set,
}: {
  room: SlackRoom;
  rooms: SlackRoom[];
  draft: RoomDraft;
  disabled: boolean;
  set: (change: Partial<RoomDraft>) => void;
}) {
  return (
    <>
      <OptionCards
        label="The agent"
        options={agentModes}
        value={draft.agent_mode}
        disabled={disabled}
        onChange={(agent_mode) => set({ agent_mode })}
      />
      <TriageSelect
        room={room}
        rooms={rooms}
        value={draft.triage_channel_id}
        disabled={disabled}
        onChange={(triage_channel_id) => set({ triage_channel_id })}
      />
      <ReplyFields draft={draft} disabled={disabled} set={set} />
    </>
  );
}

export function RoomSettingsModal({
  workspace,
  room,
  rooms,
  canManage,
  onClose,
}: {
  workspace: string;
  room: SlackRoom;
  rooms: SlackRoom[];
  canManage: boolean;
  onClose: () => void;
}) {
  const formId = useId();
  const queryClient = useQueryClient();
  const [draft, setDraft] = useState<RoomDraft>(() => draftOf(room));
  const set = (change: Partial<RoomDraft>) => setDraft((current) => ({ ...current, ...change }));
  const change = roomChange(room, draft);
  const disabled = !canManage;

  const save = useMutation({
    mutationFn: () => updateSlackRoom(workspace, room, change ?? {}),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: slackRoomsQuery(workspace, room.channel_id).queryKey });
      toast.success(`${room.name} saved.`);
      onClose();
    },
  });

  return (
    <Modal size="md" isOpen onOpenChange={(open) => (open ? undefined : onClose())}>
      <ModalHeader
        title={room.name}
        description={
          room.status === "removed"
            ? "The app is no longer in this channel. Invite @dimmi to the channel again; these settings come back with it."
            : "How dimmi watches this Slack channel."
        }
      />
      <ModalBody className="pb-4">
        <form
          id={formId}
          className="flex flex-col gap-4"
          onSubmit={(event) => {
            event.preventDefault();
            if (change) {
              save.mutate();
            }
          }}
        >
          <OptionCards
            label="Who is the customer"
            options={roomModes}
            value={draft.mode}
            disabled={disabled}
            onChange={(mode) => set({ mode })}
          />
          {draft.mode === "internal" ? null : (
            <CustomerFields room={room} rooms={rooms} draft={draft} disabled={disabled} set={set} />
          )}
          {save.error ? <p className="text-body-2-regular text-text-error-primary">{save.error.message}</p> : null}
        </form>
      </ModalBody>
      <ModalFooter>
        <Button variant="secondary" onClick={onClose}>
          {canManage ? "Cancel" : "Close"}
        </Button>
        {canManage ? (
          <Button type="submit" form={formId} loading={save.isPending} disabled={change === null}>
            Save
          </Button>
        ) : null}
      </ModalFooter>
    </Modal>
  );
}
