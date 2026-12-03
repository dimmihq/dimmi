/*
 * What a list row shows beside the customer and subject: a badge on the
 * avatar for the channel the conversation came through, who holds it, how long the customer has
 * waited for an answer, which teammates have it open right now, up
 * to three faces and then a count, and, for a reader who sees more than
 * one inbox, the inbox it sits in. The reader never sees themselves.
 */
import {
  RiChat3Line,
  RiDraftLine,
  RiGlobalLine,
  RiInstagramLine,
  RiMailLine,
  RiMessengerFill,
  RiPlugLine,
  RiTimeLine,
  RiWhatsappFill,
} from "@remixicon/react";
import type { ComponentType } from "react";

import { Focusable } from "react-aria-components";

import { SlackMark } from "@/components/application/brand/slack-mark";
import { Avatar } from "@/components/base/avatar/avatar";
import { Tooltip, TooltipTrigger } from "@/components/base/tooltip/tooltip";
import { socialLook } from "@/features/settings/social-look";
import { whatsappGreen } from "@/features/settings/whatsapp-look";
import { avatarColor } from "@/features/shell/avatar-color";
import type { Conversation, InboxSummary, Viewer } from "@/lib/api/inbox";

import { cx } from "@/utils/cx";

import { waitedFor } from "./conversations";

/*
 * How each channel's badge looks. A channel that belongs to another
 * company wears that company's mark in its own colour, the same colour
 * its settings pages use: a white glyph on a disc of the `brand` colour,
 * which reads the same in light and dark. A mark that carries its own
 * colours (`own`) sits on the neutral disc instead. dimmi's own
 * channels keep a neutral icon.
 */
interface ChannelLook {
  icon: ComponentType<{ className?: string }>;
  label: string;
  brand?: string;
  own?: boolean;
}

const channelLooks: Record<string, ChannelLook> = {
  email: { icon: RiMailLine, label: "Email" },
  widget: { icon: RiChat3Line, label: "Messenger" },
  api: { icon: RiPlugLine, label: "API" },
  slack: { icon: SlackMark, label: "Slack", own: true },
  whatsapp: { icon: RiWhatsappFill, label: "WhatsApp", brand: whatsappGreen },
  facebook: { icon: RiMessengerFill, label: socialLook.facebook.name, brand: socialLook.facebook.brand },
  instagram: { icon: RiInstagramLine, label: socialLook.instagram.name, brand: socialLook.instagram.brand },
};

/*
 * ChannelBadge marks the corner of a customer's avatar with the channel
 * the conversation came through, named in a tooltip on hover.
 */
export function ChannelBadge({ channel }: { channel: Conversation["channel"] }) {
  const known = channelLooks[channel.type];
  const Icon = known?.icon ?? RiGlobalLine;
  const label = channel.name || known?.label || channel.type;

  return (
    <TooltipTrigger>
      <Focusable>
        <span
          role="img"
          aria-label={`Via ${label}`}
          data-channel={channel.type}
          className={cx(
            "absolute -end-1 -bottom-1 grid size-5 place-items-center rounded-full shadow-xs ring-1",
            known?.brand
              ? "text-text-white ring-background-primary-default"
              : "bg-background-primary-default text-foreground-icon-secondary ring-border-button-default",
          )}
          style={known?.brand ? { backgroundColor: known.brand } : undefined}
        >
          <Icon className={cx("block", known?.own ? "size-2.5" : "size-3")} />
        </span>
      </Focusable>
      <Tooltip>Via {label}</Tooltip>
    </TooltipTrigger>
  );
}

export function AssigneeAvatar({ assignee }: { assignee: Conversation["assignee"] }) {
  if (!assignee) {
    return null;
  }

  return (
    <Avatar
      size="xs"
      color={avatarColor(assignee.name)}
      initials={assignee.name.charAt(0).toUpperCase()}
      src={assignee.avatar_url ?? undefined}
      aria-label={`Assigned to ${assignee.name}`}
      role="img"
    />
  );
}

/*
 * Waiting says how long the customer has waited, on open conversations
 * only.
 */
export function Waiting({ conversation }: { conversation: Conversation }) {
  if (conversation.status !== "open" || !conversation.waiting_since) {
    return null;
  }

  return (
    <span className="flex shrink-0 items-center gap-0.5 text-caption-1-medium text-text-tertiary">
      <RiTimeLine aria-hidden className="size-3" />
      <span>Waiting {waitedFor(conversation.waiting_since)}</span>
    </span>
  );
}

/*
 * DraftMark says the reader left a reply or note unsent here.
 */
export function DraftMark({ drafted }: { drafted: boolean }) {
  if (!drafted) {
    return null;
  }

  return (
    <span className="flex shrink-0 items-center gap-0.5 text-caption-1-medium text-text-secondary">
      <RiDraftLine aria-hidden className="size-3" />
      <span>Draft</span>
    </span>
  );
}

export function Viewers({ viewers, me }: { viewers: Viewer[] | undefined; me: string | undefined }) {
  const others = (viewers ?? []).filter((v) => v.id !== me);
  if (others.length === 0) {
    return null;
  }
  const names = others.map((v) => v.name).join(", ");

  return (
    <span role="img" aria-label={`Viewing: ${names}`} title={names} className="flex shrink-0 items-center -space-x-1">
      {others.slice(0, 3).map((v) => (
        <Avatar
          key={v.id}
          size="xs"
          color={avatarColor(v.name)}
          initials={v.name.charAt(0).toUpperCase()}
          src={v.avatar_url ?? undefined}
          className="ring-1 ring-background-primary-default"
        />
      ))}
      {others.length > 3 ? (
        <span className="ps-1.5 text-caption-1-medium text-text-tertiary">+{others.length - 3}</span>
      ) : null}
    </span>
  );
}

/*
 * InboxLabel names the inbox a conversation sits in, with the inbox's
 * own colour, once the reader sees more than one inbox, so a mixed list
 * still says where each conversation came in.
 */
export function InboxLabel({ inbox, inboxes }: { inbox: Conversation["inbox"]; inboxes: InboxSummary[] }) {
  if (inboxes.length < 2) {
    return null;
  }

  const color = inboxes.find((i) => i.id === inbox.id)?.settings?.color || undefined;

  return (
    <span className="flex min-w-0 items-center gap-1.5 text-caption-1-medium text-text-tertiary">
      <span
        aria-hidden
        className="size-2 shrink-0 rounded-full bg-foreground-icon-quaternary"
        style={color ? { backgroundColor: color } : undefined}
      />
      <span className="truncate">{inbox.name}</span>
    </span>
  );
}
