import { useEffect } from "react";
import { AccessibilityInfo, Pressable, StyleSheet } from "react-native";
import Animated, { FadeInDown, FadeOutDown } from "react-native-reanimated";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import { useStore } from "@/lib/store";
import { toast } from "@/lib/toast";
import { Text } from "./text";
import { useColors } from "./theme";

const shownFor = 5000;

export function ToastHost() {
  const colors = useColors();
  const { bottom } = useSafeAreaInsets();
  const current = useStore(toast);

  useEffect(() => {
    if (!current) {
      return;
    }
    AccessibilityInfo.announceForAccessibility?.(current.text);
    const timer = setTimeout(() => toast.set(null), shownFor);

    return () => clearTimeout(timer);
  }, [current]);

  if (!current) {
    return null;
  }

  return (
    <Animated.View
      key={current.id}
      entering={FadeInDown.duration(180)}
      exiting={FadeOutDown.duration(140)}
      role="status"
      style={[styles.toast, { bottom: bottom + 62, backgroundColor: colors.card, borderColor: colors.border }]}
    >
      <Text size={15} weight={500} style={styles.words}>
        {current.text}
      </Text>
      {current.undo ? (
        <Pressable
          role="button"
          onPress={() => {
            toast.set(null);
            current.undo?.();
          }}
          style={styles.undo}
        >
          <Text size={15} weight={500} color="accent">
            Undo
          </Text>
        </Pressable>
      ) : null}
    </Animated.View>
  );
}

const styles = StyleSheet.create({
  toast: {
    position: "absolute",
    left: 16,
    right: 16,
    minHeight: 50,
    borderRadius: 12,
    borderWidth: 1,
    paddingLeft: 16,
    paddingRight: 4,
    flexDirection: "row",
    alignItems: "center",
    boxShadow: "0 8px 24px rgba(0,0,0,0.12)",
  },
  words: { flex: 1, paddingVertical: 10 },
  undo: { height: 44, paddingHorizontal: 12, justifyContent: "center" },
});
