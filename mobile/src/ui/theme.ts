/*
 * dimmi's colors, light and dark, and the choice between them. The values
 * are the dashboard's own.
 */
import { Appearance, Platform, useColorScheme } from "react-native";

import { Store, useStore } from "@/lib/store";
import { readVault, writeVault } from "@/lib/vault";

const light = {
  ground: "#f5f5f5",
  card: "#ffffff",
  fill: "#e5e5e5",
  segment: "#ffffff",
  selected: "#e5e5e5",
  text: "#0a0a0a",
  text2: "#696969",
  text3: "#8c8c8c",
  icon: "#404040",
  line: "#e5e5e5",
  border: "#e5e5e5",
  grab: "#d4d4d4",
  accent: "#007a55",
  noteLine: "rgba(137,75,0,0.4)",
  red: "#c10007",
  soon: "#a65f00",
  switchOff: "#d4d4d4",
  highBack: "#ffd6a7",
  highText: "#7e2a0c",
  unread: "#615fff",
  whatsapp: "#1fa855",
};

export type Colors = typeof light;

const dark: Colors = {
  ground: "#171717",
  card: "#262626",
  fill: "#262626",
  segment: "#333333",
  selected: "#404040",
  text: "#fafafa",
  text2: "#a1a1a1",
  text3: "#808080",
  icon: "#d4d4d4",
  line: "#363636",
  border: "#404040",
  grab: "#525252",
  accent: "#00d492",
  noteLine: "rgba(240,177,0,0.4)",
  red: "#ff6467",
  soon: "#f0b100",
  switchOff: "#525252",
  highBack: "#3b1a0b",
  highText: "#ff8904",
  unread: "#615fff",
  whatsapp: "#1fa855",
};

export type Scheme = "light" | "dark";

const key = "dimmi.scheme";
const saved = readVault(key);
const choice = new Store<Scheme | null>(saved === "light" || saved === "dark" ? saved : null);

/*
 * follow makes the parts the phone draws, such as the keyboard, match the
 * person's choice.
 */
function follow(scheme: Scheme | null) {
  if (Platform.OS !== "web" && scheme) {
    Appearance.setColorScheme(scheme);
  }
}
follow(choice.get());

export function chooseScheme(scheme: Scheme) {
  writeVault(key, scheme);
  choice.set(scheme);
  follow(scheme);
}

/*
 * useScheme is light or dark: what the person chose in the app, else what
 * the phone is set to.
 */
export function useScheme(): Scheme {
  const chosen = useStore(choice);
  const phone = useColorScheme();

  return chosen ?? (phone === "dark" ? "dark" : "light");
}

export function useColors(): Colors {
  return useScheme() === "dark" ? dark : light;
}

export const gradients = {
  primary: "linear-gradient(#00bc7d, #009966)",
  danger: "linear-gradient(#fb2c36, #e7000b)",
};

export type ChipTone = "neutral" | "blue" | "yellow" | "purple" | "lime" | "orange";

export const chipColors: Record<Scheme, Record<ChipTone, { back: string; text: string }>> = {
  light: {
    neutral: { back: "#e5e5e5", text: "#404040" },
    blue: { back: "#bedbff", text: "#193cb8" },
    yellow: { back: "#fff085", text: "#733e0a" },
    purple: { back: "#f3e8ff", text: "#8200db" },
    lime: { back: "#d8f999", text: "#3c6300" },
    orange: { back: light.highBack, text: light.highText },
  },
  dark: {
    neutral: { back: "#404040", text: "#e5e5e5" },
    blue: { back: "#16244f", text: "#8ec5ff" },
    yellow: { back: "#3b230a", text: "#f0b100" },
    purple: { back: "#3a1160", text: "#dab2ff" },
    lime: { back: "#1c2e08", text: "#9ae600" },
    orange: { back: dark.highBack, text: dark.highText },
  },
};

const tints = [
  { back: "#8ec5ff", text: "#1c398e" },
  { back: "#d8f999", text: "#3d6300" },
  { back: "#fccee8", text: "#a3004c" },
  { back: "#d4d4d4", text: "#404040" },
] as const;

/*
 * tintOf picks a person's avatar colors, the same ones every time.
 */
export function tintOf(name: string) {
  let sum = 0;
  for (const letter of name) {
    sum = (sum * 31 + letter.charCodeAt(0)) >>> 0;
  }

  return tints[sum % tints.length] ?? tints[3];
}
