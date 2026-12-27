/*
 * What a sheet holds: its title, a way to close it and its content. The
 * phone's own sheet draws the corners, the handle and the drag.
 */
import { useRouter } from "expo-router";
import type { ReactNode } from "react";
import { Platform, ScrollView, StyleSheet, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import { IconButton } from "./button";
import { Text } from "./text";
import { type Colors, useColors } from "./theme";

/*
 * sheetOptions presents a route as a sheet: as tall as its content, or
 * resting at the given parts of the screen.
 */
export function sheetOptions(colors: Colors, detents: "fitToContents" | number[] = "fitToContents") {
  return {
    presentation: "formSheet",
    sheetAllowedDetents: detents,
    sheetCornerRadius: 24,
    sheetGrabberVisible: true,
    contentStyle: { backgroundColor: colors.ground },
  } as const;
}

export function Sheet({
  title,
  mark,
  right,
  children,
  scroll = false,
  fill = false,
}: {
  title: string;
  mark?: ReactNode;
  right?: ReactNode;
  children: ReactNode;
  scroll?: boolean;
  fill?: boolean;
}) {
  const colors = useColors();
  const { bottom } = useSafeAreaInsets();
  const router = useRouter();
  const pad = { paddingHorizontal: 16, paddingTop: 4, paddingBottom: bottom + 20 };

  return (
    <View style={{ backgroundColor: colors.ground, flex: scroll || fill ? 1 : undefined }} collapsable={false}>
      {Platform.OS === "ios" ? null : <View style={[styles.grab, { backgroundColor: colors.grab }]} />}
      <View style={styles.head}>
        {mark}
        <Text role="heading" size={17} weight={600} numberOfLines={1} style={styles.title}>
          {title}
        </Text>
        {right}
        <IconButton icon="close-line" label="Close" onPress={() => router.back()} />
      </View>
      {scroll ? (
        <ScrollView keyboardShouldPersistTaps="handled" contentContainerStyle={pad}>
          {children}
        </ScrollView>
      ) : (
        <View style={fill ? styles.fill : pad}>{children}</View>
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  grab: { width: 36, height: 5, borderRadius: 3, marginTop: 6, alignSelf: "center" },
  head: {
    height: 52,
    marginTop: Platform.OS === "ios" ? 10 : 0,
    paddingLeft: 20,
    paddingRight: 6,
    flexDirection: "row",
    alignItems: "center",
    gap: 8,
  },
  title: { flex: 1 },
  fill: { flex: 1 },
});
