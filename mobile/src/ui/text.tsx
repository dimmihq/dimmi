/*
 * Text in dimmi's type: Inter in a few sizes, colored by name. It grows
 * with the phone's text size, up to where rows still hold together.
 */
import { Text as NativeText, type StyleProp, type TextProps, type TextStyle } from "react-native";

import { type Colors, useColors } from "./theme";

const families = {
  400: "Inter_400Regular",
  500: "Inter_500Medium",
  600: "Inter_600SemiBold",
  700: "Inter_700Bold",
} as const;

export type Weight = keyof typeof families;

const sizes = {
  11: 13,
  12: 16,
  13: 18,
  14: 20,
  15: 20,
  16: 22,
  17: 22,
  20: 26,
  24: 30,
  28: 34,
  30: 40,
} as const;

export type Size = keyof typeof sizes;

export function font(size: Size, weight: Weight = 400): TextStyle {
  return {
    fontFamily: families[weight],
    fontSize: size,
    lineHeight: sizes[size],
    letterSpacing: size >= 28 ? -0.7 : size >= 20 ? -0.4 : -0.1,
  };
}

export interface Props extends TextProps {
  size?: Size;
  weight?: Weight;
  color?: keyof Colors | (string & {});
  style?: StyleProp<TextStyle>;
}

export function Text({ size = 16, weight = 400, color = "text", style, ...rest }: Props) {
  const colors = useColors();
  const shade = color in colors ? colors[color as keyof Colors] : color;

  return <NativeText maxFontSizeMultiplier={1.4} {...rest} style={[font(size, weight), { color: shade }, style]} />;
}
