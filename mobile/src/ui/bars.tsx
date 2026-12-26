/*
 * The bars around a screen: flat, edge to edge, with a hairline where
 * content scrolls under them.
 */
import { useRouter } from "expo-router";
import type { ReactNode } from "react";
import { Platform, StyleSheet, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import { IconButton } from "./button";
import { Text } from "./text";
import { useColors } from "./theme";

/*
 * NavBar tops a screen that was opened from another, with the way back.
 */
export function NavBar({ children, right, line = true }: { children?: ReactNode; right?: ReactNode; line?: boolean }) {
  const colors = useColors();
  const { top } = useSafeAreaInsets();
  const router = useRouter();
  const back = () => (router.canGoBack() ? router.back() : router.replace("/"));

  return (
    <View
      style={[
        styles.bar,
        { paddingTop: top, backgroundColor: colors.ground, borderBottomColor: line ? colors.line : "transparent" },
      ]}
    >
      <View style={styles.row}>
        <IconButton
          icon={Platform.OS === "android" ? "arrow-left-line" : "arrow-left-s-line"}
          size={Platform.OS === "android" ? 24 : 28}
          label="Back"
          onPress={back}
        />
        <View style={styles.middle}>{children}</View>
        {right}
      </View>
    </View>
  );
}

/*
 * TitleBar tops a tab with its name in large type.
 */
export function TitleBar({ title, right, line = false }: { title: string; right?: ReactNode; line?: boolean }) {
  const colors = useColors();
  const { top } = useSafeAreaInsets();

  return (
    <View
      style={[
        styles.bar,
        { paddingTop: top, backgroundColor: colors.ground, borderBottomColor: line ? colors.line : "transparent" },
      ]}
    >
      <View style={styles.row}>
        <Text role="heading" size={30} weight={700} style={styles.title}>
          {title}
        </Text>
        {right}
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  bar: { paddingHorizontal: 8, borderBottomWidth: StyleSheet.hairlineWidth },
  row: { height: 48, flexDirection: "row", alignItems: "center", gap: 2 },
  middle: { flex: 1, minWidth: 0 },
  title: { flex: 1, paddingHorizontal: 8 },
});
