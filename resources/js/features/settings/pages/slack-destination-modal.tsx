/*
 * Adding a Slack channel the team hears in, or changing one: the
 * channel, picked from those the app can post in and fixed once added,
 * what it hears about, its digests and when they arrive, which inboxes
 * count, and whether customers' words show in the post.
 */
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { type ReactNode, useId, useState } from "react";

import { SlackChannelComboBox } from "@/components/application/slack-channel-combobox/slack-channel-combobox";
import { Button } from "@/components/base/buttons/button";
import { Checkbox } from "@/components/base/checkbox/checkbox";
import { Divider } from "@/components/base/divider/divider";
import { Modal, ModalBody, ModalFooter, ModalHeader } from "@/components/base/modal/modal";
import { Select, SelectItem } from "@/components/base/select/select";
import { Switch } from "@/components/base/switch/switch";
import { inboxesQuery } from "@/lib/api/inboxes";
import {
  createChannelDestination,
  type DestinationHearing,
  destinationsQuery,
  type NotificationDestination,
  slackPostablesQuery,
  updateDestination,
} from "@/lib/api/notification-destinations";

import { defaultHearing, destinationDigests, destinationTriggers, hearingOf, toggled } from "../destinations";

const halfHours = Array.from(
  { length: 48 },
  (_, i) => `${String(Math.floor(i / 2)).padStart(2, "0")}:${i % 2 ? "30" : "00"}`,
);

/*
 * ChannelPicker picks the Slack channel a new destination posts in.
 */
function ChannelPicker({
  workspace,
  integration,
  value,
  onChange,
}: {
  workspace: string;
  integration: string;
  value: string | null;
  onChange: (channel: string) => void;
}) {
  const { data: channels = [], isPending, error } = useQuery(slackPostablesQuery(workspace, integration));

  return (
    <SlackChannelComboBox
      label="Channel"
      channels={channels}
      loading={isPending}
      value={value}
      onChange={(id) => id && onChange(id)}
      hint={error ? error.message : "Missing a private channel? Invite @dimmi to it in Slack first."}
    />
  );
}

/*
 * Section is a titled group of the form, with a line on what it sets.
 */
function Section({ title, detail, children }: { title: string; detail: string; children: ReactNode }) {
  return (
    <section className="flex flex-col gap-3">
      <div className="flex flex-col">
        <h3 className="text-body-medium text-text-primary">{title}</h3>
        <p className="text-body-2-regular text-text-tertiary">{detail}</p>
      </div>
      <div className="flex flex-col gap-3">{children}</div>
    </section>
  );
}

/*
 * Option is one setting the channel can have on or off.
 */
function Option({
  label,
  detail,
  on,
  onChange,
}: {
  label: string;
  detail: string;
  on: boolean;
  onChange: (on: boolean) => void;
}) {
  return (
    <div className="flex items-start justify-between gap-4">
      <div className="flex min-w-0 flex-col">
        <span className="text-body-regular text-text-primary">{label}</span>
        <span className="text-body-2-regular text-text-tertiary">{detail}</span>
      </div>
      <Switch aria-label={label} size="sm" isSelected={on} onChange={onChange} />
    </div>
  );
}

/*
 * InboxPicker narrows the destination to some inboxes, or every one.
 */
function InboxPicker({
  workspace,
  value,
  onChange,
}: {
  workspace: string;
  value: string[] | null;
  onChange: (inboxes: string[] | null) => void;
}) {
  const { data: inboxes = [] } = useQuery(inboxesQuery(workspace));

  return (
    <>
      <Option
        label="Every inbox"
        detail="Turn off to pick the inboxes this channel hears about."
        on={value === null}
        onChange={(all) => onChange(all ? null : [])}
      />
      {value === null ? null : (
        <div className="flex flex-col gap-2 border-l border-separator-border pl-4">
          {inboxes.map((inbox) => (
            <Checkbox
              key={inbox.id}
              size="sm"
              isSelected={value.includes(inbox.id)}
              onChange={(on) => onChange(toggled(value, inbox.id, on))}
            >
              {inbox.name}
            </Checkbox>
          ))}
        </div>
      )}
    </>
  );
}

/*
 * HearingFields are what the channel hears about and how.
 */
function HearingFields({
  workspace,
  hearing,
  set,
}: {
  workspace: string;
  hearing: DestinationHearing;
  set: (change: Partial<DestinationHearing>) => void;
}) {
  return (
    <>
      <Section title="Post when" detail="Each of these posts the conversation's card in the channel.">
        {destinationTriggers.map((trigger) => (
          <Option
            key={trigger.id}
            label={trigger.label}
            detail={trigger.detail}
            on={hearing.triggers.includes(trigger.id)}
            onChange={(on) => set({ triggers: toggled(hearing.triggers, trigger.id, on) })}
          />
        ))}
        <Option
          label="Conversations the agent is answering"
          detail="Off, the channel hears only about what the team handles."
          on={hearing.include_ai_handled}
          onChange={(include_ai_handled) => set({ include_ai_handled })}
        />
      </Section>
      <Divider />
      <Section title="Digests" detail="Round-ups posted once a day or once a week.">
        {destinationDigests.map((digest) => (
          <Option
            key={digest.id}
            label={digest.label}
            detail={digest.detail}
            on={hearing.digests.includes(digest.id)}
            onChange={(on) => set({ digests: toggled(hearing.digests, digest.id, on) })}
          />
        ))}
        {hearing.digests.length > 0 ? (
          <Select
            label="Send digests at"
            selectedKey={hearing.digest_time}
            onSelectionChange={(next) => next !== null && set({ digest_time: String(next) })}
          >
            {halfHours.map((time) => (
              <SelectItem key={time} id={time} textValue={time}>
                {time}
              </SelectItem>
            ))}
          </Select>
        ) : null}
      </Section>
      <Divider />
      <Section title="What reaches the channel" detail="Which conversations count, and what a post shows.">
        <InboxPicker workspace={workspace} value={hearing.inbox_ids} onChange={(inbox_ids) => set({ inbox_ids })} />
        <Option
          label="Show the customer's message"
          detail="Off, posts name the conversation without the customer's words."
          on={hearing.show_previews}
          onChange={(show_previews) => set({ show_previews })}
        />
      </Section>
    </>
  );
}

export function SlackDestinationModal({
  workspace,
  integration,
  destination,
  onClose,
}: {
  workspace: string;
  integration: string;
  destination: NotificationDestination | null;
  onClose: () => void;
}) {
  const formId = useId();
  const queryClient = useQueryClient();
  const [channel, setChannel] = useState<string | null>(null);
  const [hearing, setHearing] = useState<DestinationHearing>(() =>
    destination ? hearingOf(destination) : defaultHearing,
  );
  const set = (change: Partial<DestinationHearing>) => setHearing((current) => ({ ...current, ...change }));

  const save = useMutation({
    mutationFn: () => {
      if (!destination) {
        return createChannelDestination(workspace, integration, channel ?? "", hearing);
      }
      const { inbox_ids, ...rest } = hearing;

      return updateDestination(
        workspace,
        destination.id,
        inbox_ids ? { ...rest, inbox_ids } : { ...rest, all_inboxes: true },
      );
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: destinationsQuery(workspace).queryKey });
      onClose();
    },
  });

  const ready = destination !== null || channel !== null;

  return (
    <Modal size="md" isOpen onOpenChange={(open) => (open ? undefined : onClose())}>
      <ModalHeader
        title={destination ? `#${destination.slack_channel_name ?? destination.name}` : "Post to a Slack channel"}
        description="The team hears about conversations here, and gets the digests you pick."
      />
      <ModalBody className="pb-4">
        <form
          id={formId}
          className="flex flex-col gap-5"
          onSubmit={(event) => {
            event.preventDefault();
            if (ready) {
              save.mutate();
            }
          }}
        >
          {destination ? null : (
            <ChannelPicker workspace={workspace} integration={integration} value={channel} onChange={setChannel} />
          )}
          <HearingFields workspace={workspace} hearing={hearing} set={set} />
          {save.error ? <p className="text-body-2-regular text-text-error-primary">{save.error.message}</p> : null}
        </form>
      </ModalBody>
      <ModalFooter>
        <Button variant="secondary" onClick={onClose}>
          Cancel
        </Button>
        <Button type="submit" form={formId} loading={save.isPending} disabled={!ready}>
          {destination ? "Save" : "Add channel"}
        </Button>
      </ModalFooter>
    </Modal>
  );
}
