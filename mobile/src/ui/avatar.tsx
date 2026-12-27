import { Image } from "expo-image";
import { View } from "react-native";

import { authHeaders } from "@/lib/api/client";
import { useSession } from "@/lib/session";
import { Text } from "./text";
import { tintOf, useColors } from "./theme";

/*
 * pictureSource is where a picture is: anywhere on the web, or on the
 * app's own server, which wants to know who is asking.
 */
export function pictureSource(server: string, url: string) {
  if (/^https?:\/\//.test(url) && !url.startsWith(`${server}/`)) {
    return { uri: url };
  }

  return { uri: url.startsWith("/") ? server + url : url, headers: authHeaders() };
}

/*
 * Avatar is a person's picture, or their first letter on their color.
 */
export function Avatar({ name, url, size = 36 }: { name: string; url?: string | null; size?: number }) {
  const { server } = useSession();
  const tint = tintOf(name);
  const round = { width: size, height: size, borderRadius: size / 2 };

  return (
    <View
      aria-hidden
      style={[
        round,
        { backgroundColor: tint.back, alignItems: "center", justifyContent: "center", overflow: "hidden" },
      ]}
    >
      <Text
        allowFontScaling={false}
        weight={500}
        color={tint.text}
        style={{ fontSize: Math.round(size * 0.42), lineHeight: Math.round(size * 0.56) }}
      >
        {(name.trim()[0] ?? "?").toUpperCase()}
      </Text>
      {url ? (
        <Image source={pictureSource(server, url)} style={[round, { position: "absolute" }]} contentFit="cover" />
      ) : null}
    </View>
  );
}

/*
 * NoAvatar stands where nobody is assigned.
 */
export function NoAvatar({ size = 24 }: { size?: number }) {
  const { border } = useColors();

  return (
    <View
      aria-hidden
      style={{
        width: size,
        height: size,
        borderRadius: size / 2,
        borderWidth: 1.5,
        borderStyle: "dashed",
        borderColor: border,
      }}
    />
  );
}
