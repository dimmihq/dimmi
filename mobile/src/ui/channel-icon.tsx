import type { Conversation } from "@/lib/api/inbox";
import { Icon, type IconName } from "./icon";

const icons: Record<string, IconName> = {
  email: "mail-line",
  widget: "chat-3-line",
  whatsapp: "whatsapp-fill",
  slack: "slack-line",
  instagram: "instagram-line",
  facebook: "facebook-circle-line",
};

export function ChannelIcon({ channel, size = 15 }: { channel: Conversation["channel"]; size?: number }) {
  return (
    <Icon
      name={icons[channel.type] ?? "global-line"}
      size={size}
      color={channel.type === "whatsapp" ? "whatsapp" : "text2"}
    />
  );
}
