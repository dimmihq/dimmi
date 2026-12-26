/*
 * Calls draws what the person sees of voice calls, over whatever screen
 * they are on: who is calling, then the call itself. A call made small
 * leaves a bar at the top to come back by.
 */
import { useInfiniteQuery } from "@tanstack/react-query";
import { setAudioModeAsync, useAudioPlayer } from "expo-audio";
import { useRouter } from "expo-router";
import { type ReactNode, useEffect } from "react";
import { BackHandler, Keyboard, Platform, Pressable, StyleSheet, Vibration, View } from "react-native";
import Animated, {
  cancelAnimation,
  FadeIn,
  FadeOut,
  useAnimatedStyle,
  useReducedMotion,
  useSharedValue,
  withRepeat,
  withTiming,
} from "react-native-reanimated";
import { SafeAreaInsetsContext, useSafeAreaInsets } from "react-native-safe-area-context";
import { FullWindowOverlay } from "react-native-screens";

import type { RingingCall } from "@/lib/api/calls";
import { type Message, messagesQuery } from "@/lib/api/inbox";
import { newestFirst } from "@/lib/messages";
import { useStore } from "@/lib/store";
import { useNow } from "@/lib/use-now";
import { Avatar } from "@/ui/avatar";
import { Icon, type IconName } from "@/ui/icon";
import { Text } from "@/ui/text";
import { type CurrentCall, decline, desk, hangUp, mute, pickUp, shrink, speaker, stopRinging } from "./desk";

/* A call looks the same in light and dark, as a phone's does. */
const night = {
  ground: "#121212",
  text: "#fafafa",
  quiet: "#a1a1a1",
  bubble: "#262626",
  key: "#333333",
  live: "#00d492",
};
const go = "#009966";
const stop = "#e7000b";

const callerOf = (call: RingingCall) => call.visitor.name || "A visitor";

function useClock(since: number | null): string {
  const now = useNow(1000);
  if (since === null) {
    return "Connecting…";
  }
  const seconds = Math.max(0, Math.floor((now - since) / 1000));

  return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, "0")}`;
}

/*
 * RoundKey is one of the large round buttons of a call.
 */
function RoundKey({
  icon,
  label,
  onPress,
  back = night.key,
  ink = "#ffffff",
  down = false,
  pressed,
}: {
  icon: IconName;
  label: string;
  onPress: () => void;
  back?: string;
  ink?: string;
  down?: boolean;
  pressed?: boolean;
}) {
  return (
    <View style={styles.key}>
      <Pressable
        role="button"
        accessibilityLabel={label}
        accessibilityState={pressed === undefined ? undefined : { selected: pressed }}
        onPress={onPress}
        style={({ pressed: held }) => [styles.round, { backgroundColor: back, opacity: held ? 0.7 : 1 }]}
      >
        <View style={down ? styles.down : undefined}>
          <Icon name={icon} size={29} color={ink} />
        </View>
      </Pressable>
      <Text size={14} color={night.text} aria-hidden>
        {label}
      </Text>
    </View>
  );
}

/*
 * Pulse is the ring that spreads from the caller's picture.
 */
function Pulse() {
  const still = useReducedMotion();
  const spread = useSharedValue(0);
  useEffect(() => {
    if (!still) {
      spread.value = withRepeat(withTiming(1, { duration: 1500 }), -1);
    }

    return () => cancelAnimation(spread);
  }, [spread, still]);
  const look = useAnimatedStyle(() => ({
    opacity: 0.5 * (1 - spread.value),
    transform: [{ scale: 1 + spread.value * 0.35 }],
  }));

  return <Animated.View style={[styles.pulse, look]} />;
}

/*
 * Ringer sounds and shakes for as long as it is drawn. A phone set to
 * silent only shakes.
 */
function Ringer() {
  const player = useAudioPlayer(require("../../../assets/ring.wav"));
  useEffect(() => {
    void setAudioModeAsync({ playsInSilentMode: false }).catch(() => undefined);
    player.loop = true;
    player.play();
    Vibration.vibrate([0, 800, 2200], true);

    return () => Vibration.cancel();
  }, [player]);

  return null;
}

function Ringing({ workspace, call }: { workspace: string; call: RingingCall }) {
  const { top, bottom } = useSafeAreaInsets();
  const now = useNow(1000);
  const left = Math.ceil((Date.parse(call.expires_at) - now) / 1000);
  const over = left < 0;
  useEffect(() => Keyboard.dismiss(), []);
  useEffect(() => {
    if (over) {
      stopRinging(call.call_id);
    }
  }, [over, call.call_id]);

  return (
    <Animated.View
      entering={FadeIn.duration(180)}
      exiting={FadeOut.duration(140)}
      accessibilityViewIsModal
      style={[styles.page, { paddingTop: top + 56, paddingBottom: bottom + 32 }]}
    >
      <Ringer />
      <View style={styles.picture}>
        <Pulse />
        <Avatar name={callerOf(call)} size={104} />
      </View>
      <Text role="heading" size={30} weight={600} color={night.text} numberOfLines={2} style={styles.name}>
        {callerOf(call)}
      </Text>
      <Text color={night.quiet}>Messenger call</Text>
      <Text role="alert" color={night.text} style={styles.asking}>
        On the line with your AI agent, asking for a person
      </Text>
      <View style={styles.grow} />
      <Text size={14} color={night.quiet} style={styles.left}>
        {`${Math.max(0, left)} seconds to pick up`}
      </Text>
      <View style={styles.pair}>
        <RoundKey icon="phone-fill" label="Decline" down back={stop} onPress={() => decline(workspace, call)} />
        <RoundKey icon="phone-fill" label="Pick up" back={go} onPress={() => pickUp(workspace, call)} />
      </View>
    </Animated.View>
  );
}

const saidBefore = (message: Message) => message.type === "message" && !message.deleted_at && Boolean(message.body);

/*
 * Before is the last of what the customer and the agent said, so the
 * person knows what the call is about.
 */
function Before({ workspace, conversation }: { workspace: string; conversation: string }) {
  const { data } = useInfiniteQuery(messagesQuery(workspace, conversation));
  const last = newestFirst(data).filter(saidBefore).slice(0, 3).reverse();
  if (last.length === 0) {
    return null;
  }

  return (
    <View style={styles.before}>
      <Text size={13} weight={500} color={night.quiet} style={styles.centered}>
        In the conversation
      </Text>
      {last.map((message) => {
        const theirs = message.author.type === "contact";

        return (
          <View key={message.id} style={{ alignItems: theirs ? "flex-start" : "flex-end", gap: 5 }}>
            <View style={styles.bubble}>
              <Text size={15} color={night.text} numberOfLines={4}>
                {message.body}
              </Text>
            </View>
            <Text size={13} weight={500} color={night.quiet} style={styles.by}>
              {message.author.name}
            </Text>
          </View>
        );
      })}
    </View>
  );
}

function OnCall({ current }: { current: CurrentCall }) {
  const { top, bottom } = useSafeAreaInsets();
  const router = useRouter();
  const clock = useClock(current.since);
  const { call, muted } = current;
  useEffect(() => {
    const back = BackHandler.addEventListener("hardwareBackPress", () => {
      shrink(true);

      return true;
    });

    return () => back.remove();
  }, []);
  const chat = () => {
    shrink(true);
    router.navigate({ pathname: "/conversation/[id]", params: { id: call.conversation_id } });
  };

  return (
    <View accessibilityViewIsModal style={[styles.page, { paddingTop: top + 6, paddingBottom: bottom + 18 }]}>
      <Pressable
        role="button"
        accessibilityLabel="Keep talking and use the app"
        onPress={() => shrink(true)}
        style={styles.shrink}
      >
        <Icon name="arrow-down-s-line" size={28} color={night.text} />
      </Pressable>
      <Avatar name={callerOf(call)} size={80} />
      <Text role="heading" size={28} weight={600} color={night.text} numberOfLines={1} style={styles.with}>
        {callerOf(call)}
      </Text>
      <Text color={current.since === null ? night.quiet : night.live} style={styles.clock}>
        {clock}
      </Text>
      <View style={styles.middle}>
        <Before workspace={current.workspace} conversation={call.conversation_id} />
      </View>
      <View style={styles.keys}>
        <RoundKey
          icon={muted ? "mic-off-fill" : "mic-fill"}
          label={muted ? "Unmute" : "Mute"}
          back={muted ? "#ffffff" : night.key}
          ink={muted ? "#0a0a0a" : "#ffffff"}
          onPress={() => mute(!muted)}
        />
        <RoundKey
          icon="volume-up-fill"
          label="Speaker"
          pressed={current.speaker}
          back={current.speaker ? "#ffffff" : night.key}
          ink={current.speaker ? "#0a0a0a" : "#ffffff"}
          onPress={() => speaker(!current.speaker)}
        />
        <RoundKey icon="chat-3-fill" label="Chat" onPress={chat} />
        <RoundKey icon="phone-fill" label="Hang up" down back={stop} onPress={hangUp} />
      </View>
    </View>
  );
}

/*
 * CallBar tops the app while a call goes on behind it.
 */
export function CallBar() {
  const { current } = useStore(desk);
  const { top } = useSafeAreaInsets();
  const clock = useClock(current?.since ?? null);
  if (!current?.small) {
    return null;
  }

  return (
    <View style={[styles.bar, { paddingTop: top }]}>
      <Pressable
        role="button"
        accessibilityLabel="Return to the call"
        onPress={() => shrink(false)}
        style={styles.back}
      >
        <Icon name="phone-fill" size={18} color="#ffffff" />
        <Text size={15} weight={500} color="#ffffff" numberOfLines={1} style={styles.grow}>
          {callerOf(current.call)}
        </Text>
        <Text size={15} weight={500} color="#ffffff" style={styles.digits}>
          {clock}
        </Text>
      </Pressable>
      <Pressable role="button" accessibilityLabel="Hang up" onPress={hangUp} style={styles.end}>
        <Text size={15} weight={500} color="#ffffff">
          Hang up
        </Text>
      </Pressable>
    </View>
  );
}

/*
 * UnderBar keeps the screens below the bar of a call: it already leaves
 * room for the top of the phone.
 */
export function UnderBar({ children }: { children: ReactNode }) {
  const insets = useSafeAreaInsets();
  const { current } = useStore(desk);

  return (
    <SafeAreaInsetsContext.Provider value={current?.small ? { ...insets, top: 0 } : insets}>
      <View style={styles.grow}>{children}</View>
    </SafeAreaInsetsContext.Provider>
  );
}

export function Calls({ workspace }: { workspace: string }) {
  const { ringing, current } = useStore(desk);
  const first = ringing[0];
  const page = current ? (
    current.small ? null : (
      <OnCall current={current} />
    )
  ) : first ? (
    <Ringing key={first.call_id} workspace={workspace} call={first} />
  ) : null;

  // On an iPhone an open sheet would cover it otherwise.
  return page && Platform.OS === "ios" ? <FullWindowOverlay>{page}</FullWindowOverlay> : page;
}

const styles = StyleSheet.create({
  page: {
    ...StyleSheet.absoluteFill,
    alignItems: "center",
    paddingHorizontal: 20,
    backgroundColor: night.ground,
  },
  grow: { flex: 1 },
  picture: { width: 112, height: 112, alignItems: "center", justifyContent: "center" },
  pulse: {
    position: "absolute",
    width: 112,
    height: 112,
    borderRadius: 56,
    borderWidth: 2,
    borderColor: "#00bc7d",
  },
  name: { marginTop: 24, marginBottom: 6, textAlign: "center" },
  asking: { marginTop: 22, maxWidth: 260, textAlign: "center" },
  left: { marginBottom: 24, fontVariant: ["tabular-nums"] },
  pair: { width: 270, flexDirection: "row", justifyContent: "space-between" },
  key: { width: 82, alignItems: "center", gap: 8 },
  round: { width: 70, height: 70, borderRadius: 35, alignItems: "center", justifyContent: "center" },
  down: { transform: [{ rotate: "135deg" }] },
  shrink: { alignSelf: "flex-start", width: 44, height: 44, marginLeft: -8, justifyContent: "center" },
  with: { marginTop: 14, marginBottom: 4 },
  clock: { fontVariant: ["tabular-nums"] },
  middle: { flex: 1, width: "100%", justifyContent: "center", overflow: "hidden" },
  before: { gap: 12 },
  centered: { textAlign: "center" },
  bubble: {
    maxWidth: 270,
    borderRadius: 20,
    paddingVertical: 11,
    paddingHorizontal: 13,
    backgroundColor: night.bubble,
  },
  by: { paddingHorizontal: 4 },
  keys: { width: "100%", flexDirection: "row", justifyContent: "space-between" },
  bar: { flexDirection: "row", backgroundColor: "#007a55" },
  back: { flex: 1, height: 48, paddingHorizontal: 16, flexDirection: "row", alignItems: "center", gap: 10 },
  digits: { fontVariant: ["tabular-nums"] },
  end: {
    height: 48,
    paddingHorizontal: 16,
    justifyContent: "center",
    borderLeftWidth: 1,
    borderLeftColor: "rgba(255,255,255,0.25)",
  },
});
