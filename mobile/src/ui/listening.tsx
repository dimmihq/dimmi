import { useEffect } from "react";
import { StyleSheet, View } from "react-native";
import Animated, { useAnimatedStyle, useSharedValue, withDelay, withRepeat, withTiming } from "react-native-reanimated";

import { SmallButton } from "./button";
import { Text } from "./text";
import { useColors } from "./theme";

const bars = [
  { height: 7, delay: 0 },
  { height: 13, delay: 160 },
  { height: 16, delay: 80 },
  { height: 9, delay: 240 },
];

function Bar({ height, delay }: { height: number; delay: number }) {
  const { accent } = useColors();
  const size = useSharedValue(0.4);

  useEffect(() => {
    size.value = withDelay(delay, withRepeat(withTiming(1, { duration: 420 }), -1, true));
  }, [size, delay]);
  const grown = useAnimatedStyle(() => ({ transform: [{ scaleY: size.value }] }));

  return <Animated.View style={[styles.bar, { height, backgroundColor: accent }, grown]} />;
}

/*
 * Listening shows while the phone transcribes, with the way to stop.
 */
export function Listening({ onStop, words = true }: { onStop: () => void; words?: boolean }) {
  return (
    <View style={[styles.row, words && styles.wide]}>
      <View style={styles.bars} accessibilityLabel="Listening" role="img">
        {bars.map((bar) => (
          <Bar key={bar.height} {...bar} />
        ))}
      </View>
      {words ? (
        <Text role="status" size={15} weight={500} color="accent" style={styles.words}>
          Listening…
        </Text>
      ) : null}
      <SmallButton label="Done" accessibilityLabel="Stop dictation" onPress={onStop} />
    </View>
  );
}

const styles = StyleSheet.create({
  row: { flexDirection: "row", alignItems: "center", gap: 10 },
  wide: { flex: 1, paddingLeft: 10 },
  bars: { flexDirection: "row", alignItems: "center", gap: 3, height: 16 },
  bar: { width: 3, borderRadius: 1 },
  words: { flex: 1 },
});
