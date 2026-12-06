/*
 * Picking one Slack channel from a list the app already fetched. The
 * field carries Slack's mark so it reads as Slack at a glance; typing
 * narrows the list, each row says whether its channel is public or
 * private, and skeleton rows stand in while the channels load. A
 * picker that may be left empty names that choice, such as "Nowhere",
 * as its first row.
 */
import { RiForbidLine, RiHashtag, RiLockLine } from "@remixicon/react";
import { useFilter } from "react-aria-components";

import { SlackMark } from "@/components/application/brand/slack-mark";
import { ComboBox, ComboBoxItem } from "@/components/base/combobox/combobox";
import type { InputSize } from "@/components/base/input/input";
import { Skeleton } from "@/components/base/skeleton/skeleton";

export interface SlackChannelChoice {
  id: string;
  name: string;
  is_private?: boolean;
  /** A second line, such as the Slack workspace when there are several. */
  detail?: string;
}

/*
 * none is the id of the row that picks no channel.
 */
const none = "__none__";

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
  label,
  "aria-label": ariaLabel,
  channels,
  loading,
  value,
  onChange,
  noneLabel,
  hint,
  autoFocus,
  size,
  isDisabled,
  className,
}: {
  label?: string;
  "aria-label"?: string;
  channels: SlackChannelChoice[];
  loading: boolean;
  value: string | null;
  onChange: (id: string | null) => void;
  /** Offers no channel as a choice, under this name. */
  noneLabel?: string;
  hint?: string;
  autoFocus?: boolean;
  size?: InputSize;
  isDisabled?: boolean;
  className?: string;
}) {
  const { contains } = useFilter({ sensitivity: "base" });
  const items: (SlackChannelChoice & { empty?: boolean })[] = loading
    ? []
    : [...(noneLabel ? [{ id: none, name: noneLabel, empty: true }] : []), ...channels];

  return (
    <ComboBox<SlackChannelChoice & { empty?: boolean }>
      label={label}
      aria-label={ariaLabel}
      hint={hint}
      autoFocus={autoFocus}
      size={size}
      isDisabled={isDisabled}
      className={className}
      placeholder="Search channels"
      leadingIcon={SlackMark}
      menuTrigger="focus"
      defaultItems={items}
      defaultFilter={(text, input) => contains(text, input.replace(/^#/, ""))}
      selectedKey={value ?? (noneLabel ? none : null)}
      onSelectionChange={(key) => key !== null && onChange(key === none ? null : String(key))}
      emptyMessage={loading ? <Loading /> : "No channel matches."}
    >
      {(channel) => {
        const Mark = channel.empty ? RiForbidLine : channel.is_private ? RiLockLine : RiHashtag;
        const name = channel.empty ? channel.name : bare(channel.name);

        return (
          <ComboBoxItem id={channel.id} textValue={channel.detail ? `${name} (${channel.detail})` : name}>
            <Mark aria-hidden className="size-4 shrink-0 text-foreground-icon-tertiary" />
            <span className="min-w-0 flex-1 truncate">{name}</span>
            {channel.detail && <span className="shrink-0 text-text-tertiary">{channel.detail}</span>}
          </ComboBoxItem>
        );
      }}
    </ComboBox>
  );
}
