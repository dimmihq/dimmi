/*
 * Picking one Slack channel from a list the app already fetched. The
 * field carries Slack's mark so it reads as Slack at a glance; typing
 * narrows the list, each row says whether its channel is public or
 * private, and skeleton rows stand in while the channels load.
 */
import { RiHashtag, RiLockLine } from "@remixicon/react";
import { useFilter } from "react-aria-components";

import { SlackMark } from "@/components/application/brand/slack-mark";
import { ComboBox, ComboBoxItem } from "@/components/base/combobox/combobox";
import { Skeleton } from "@/components/base/skeleton/skeleton";

export interface SlackChannelChoice {
  id: string;
  name: string;
  is_private?: boolean;
}

/*
 * bare is a channel's name without the # Slack shows before it.
 */
const bare = (name: string) => name.replace(/^#/, "");

function Loading() {
  return (
    <div role="status" aria-label="Loading channels" className="flex flex-col gap-1 py-1">
      {[0, 1, 2, 3].map((row) => (
        <div key={row} className="flex items-center gap-2 px-2 py-2">
          <Skeleton shape="circle" className="size-3.5" />
          <Skeleton shape="text" className="h-3.5 w-40" />
        </div>
      ))}
    </div>
  );
}

export function SlackChannelComboBox({
  label = "Slack channel",
  channels,
  loading,
  value,
  onChange,
  hint,
  autoFocus,
}: {
  label?: string;
  channels: SlackChannelChoice[];
  loading: boolean;
  value: string | null;
  onChange: (id: string) => void;
  hint?: string;
  autoFocus?: boolean;
}) {
  const { contains } = useFilter({ sensitivity: "base" });

  return (
    <ComboBox<SlackChannelChoice>
      label={label}
      hint={hint}
      autoFocus={autoFocus}
      placeholder={loading ? "Loading channels…" : "Search channels"}
      leadingIcon={SlackMark}
      menuTrigger="focus"
      defaultItems={loading ? [] : channels}
      defaultFilter={(text, input) => contains(text, input.replace(/^#/, ""))}
      selectedKey={value}
      onSelectionChange={(key) => key !== null && onChange(String(key))}
      emptyMessage={loading ? <Loading /> : "No channel matches."}
    >
      {(channel) => {
        const Mark = channel.is_private ? RiLockLine : RiHashtag;

        return (
          <ComboBoxItem id={channel.id} textValue={bare(channel.name)}>
            <Mark aria-hidden className="size-4 shrink-0 text-foreground-icon-tertiary" />
            <span className="min-w-0 flex-1 truncate">{bare(channel.name)}</span>
          </ComboBoxItem>
        );
      }}
    </ComboBox>
  );
}
