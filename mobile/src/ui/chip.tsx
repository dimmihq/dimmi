import { View } from "react-native";

import { Text } from "./text";
import { type ChipTone, chipColors, useScheme } from "./theme";

export function Chip({ label, tone = "neutral" }: { label: string; tone?: ChipTone }) {
  const { back, text } = chipColors[useScheme()][tone];

  return (
    <View style={{ backgroundColor: back, borderRadius: 6, paddingHorizontal: 6, paddingVertical: 2 }}>
      <Text size={12} weight={500} color={text} numberOfLines={1} style={{ letterSpacing: 0.15 }}>
        {label}
      </Text>
    </View>
  );
}
