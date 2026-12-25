import { StyleSheet, View } from "react-native";
import Svg, { Path } from "react-native-svg";

import type { Conversation } from "@/lib/api/inbox";
import { Icon, type IconName } from "./icon";

/*
 * The marks of the channels that belong to another company, as the
 * dashboard draws them: a white glyph on a disc of the company's color.
 */
const brands: Record<string, { icon: IconName; color: string }> = {
  whatsapp: { icon: "whatsapp-fill", color: "#25D366" },
  facebook: { icon: "messenger-fill", color: "#0866FF" },
  instagram: { icon: "instagram-line", color: "#E1306C" },
};

const own: Record<string, IconName> = {
  email: "mail-line",
  widget: "chat-3-line",
  api: "plug-line",
};

const slack = [
  {
    color: "#E01E5A",
    path: "M25.8 77.6c0 7.1-5.8 12.9-12.9 12.9S0 84.7 0 77.6s5.8-12.9 12.9-12.9h12.9v12.9zm6.5 0c0-7.1 5.8-12.9 12.9-12.9s12.9 5.8 12.9 12.9v32.3c0 7.1-5.8 12.9-12.9 12.9s-12.9-5.8-12.9-12.9V77.6z",
  },
  {
    color: "#36C5F0",
    path: "M45.2 25.8c-7.1 0-12.9-5.8-12.9-12.9S38.1 0 45.2 0s12.9 5.8 12.9 12.9v12.9H45.2zm0 6.5c7.1 0 12.9 5.8 12.9 12.9s-5.8 12.9-12.9 12.9H12.9C5.8 58.1 0 52.3 0 45.2s5.8-12.9 12.9-12.9h32.3z",
  },
  {
    color: "#2EB67D",
    path: "M97 45.2c0-7.1 5.8-12.9 12.9-12.9s12.9 5.8 12.9 12.9-5.8 12.9-12.9 12.9H97V45.2zm-6.5 0c0 7.1-5.8 12.9-12.9 12.9s-12.9-5.8-12.9-12.9V12.9C64.7 5.8 70.5 0 77.6 0s12.9 5.8 12.9 12.9v32.3z",
  },
  {
    color: "#ECB22E",
    path: "M77.6 97c7.1 0 12.9 5.8 12.9 12.9s-5.8 12.9-12.9 12.9-12.9-5.8-12.9-12.9V97h12.9zm0-6.5c-7.1 0-12.9-5.8-12.9-12.9s5.8-12.9 12.9-12.9h32.3c7.1 0 12.9 5.8 12.9 12.9s-5.8 12.9-12.9 12.9H77.6z",
  },
];

/*
 * ChannelIcon marks where a conversation came from.
 */
export function ChannelIcon({ channel }: { channel: Conversation["channel"] }) {
  const brand = brands[channel.type];
  if (brand) {
    return (
      <View style={[styles.disc, { backgroundColor: brand.color }]}>
        <Icon name={brand.icon} size={12} color="#ffffff" />
      </View>
    );
  }
  if (channel.type === "slack") {
    return (
      <Svg width={15} height={15} viewBox="0 0 122.8 122.8" aria-hidden>
        {slack.map(({ color, path }) => (
          <Path key={color} d={path} fill={color} />
        ))}
      </Svg>
    );
  }

  return <Icon name={own[channel.type] ?? "global-line"} size={15} color="text2" />;
}

const styles = StyleSheet.create({
  disc: { width: 18, height: 18, borderRadius: 9, alignItems: "center", justifyContent: "center" },
});
