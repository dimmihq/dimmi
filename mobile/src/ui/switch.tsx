import * as Haptics from "expo-haptics";
import { useEffect } from "react";
import { Pressable, StyleSheet } from "react-native";
import Animated, { useAnimatedStyle, useSharedValue, withSpring } from "react-native-reanimated";

import { gradients, useColors } from "./theme";

/*
 * Switch is dimmi's switch, on in green, at the size of the phone's own.
 */
export function Switch({
  label,
  on,
  onChange,
  disabled,
}: {
  label: string;
  on: boolean;
  onChange: (on: boolean) => void;
  disabled?: boolean;
}) {
  const { switchOff } = useColors();
  const at = useSharedValue(on ? 1 : 0);

  useEffect(() => {
    at.value = withSpring(on ? 1 : 0, { duration: 260, dampingRatio: 1 });
  }, [at, on]);
  const knob = useAnimatedStyle(() => ({ transform: [{ translateX: at.value * 20 }] }));

  return (
    <Pressable
      role="switch"
      accessibilityLabel={label}
      accessibilityState={{ checked: on, disabled }}
      disabled={disabled}
      hitSlop={8}
      onPress={() => {
        void Haptics.selectionAsync().catch(() => undefined);
        onChange(!on);
      }}
      style={[
        styles.track,
        on ? { backgroundColor: "#009966", backgroundImage: gradients.primary } : { backgroundColor: switchOff },
        disabled && styles.disabled,
      ]}
    >
      <Animated.View style={[styles.knob, knob]} />
    </Pressable>
  );
}

const styles = StyleSheet.create({
  track: { width: 50, height: 30, borderRadius: 15, padding: 3 },
  disabled: { opacity: 0.5 },
  knob: {
    width: 24,
    height: 24,
    borderRadius: 12,
    backgroundColor: "#ffffff",
    boxShadow: "0 2px 3px rgba(0,0,0,0.12)",
  },
});
