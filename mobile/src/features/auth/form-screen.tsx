import type { ReactNode } from "react";
import { StyleSheet, View } from "react-native";
import { KeyboardAwareScrollView } from "react-native-keyboard-controller";

import { NavBar } from "@/ui/bars";
import { Text } from "@/ui/text";
import { useColors } from "@/ui/theme";

export function FormHead({ title, detail }: { title: string; detail: string }) {
  return (
    <View style={{ gap: 6 }}>
      <Text role="heading" size={28} weight={600}>
        {title}
      </Text>
      <Text color="text2">{detail}</Text>
    </View>
  );
}

/*
 * FormScreen is one step of signing in, kept clear of the keyboard.
 */
export function FormScreen({ title, detail, children }: { title: string; detail: string; children: ReactNode }) {
  const { ground } = useColors();

  return (
    <View style={{ flex: 1, backgroundColor: ground }}>
      <NavBar line={false} />
      <KeyboardAwareScrollView
        keyboardShouldPersistTaps="handled"
        bottomOffset={24}
        contentContainerStyle={styles.page}
      >
        <FormHead title={title} detail={detail} />
        {children}
      </KeyboardAwareScrollView>
    </View>
  );
}

/*
 * Problem says what went wrong with the whole form.
 */
export function Problem({ children }: { children?: string | null }) {
  return children ? (
    <Text role="alert" size={15} color="red">
      {children}
    </Text>
  ) : null;
}

export function Or() {
  const { line } = useColors();
  const rule = { flex: 1, height: StyleSheet.hairlineWidth, backgroundColor: line };

  return (
    <View style={styles.or}>
      <View style={rule} />
      <Text size={14} color="text2">
        or
      </Text>
      <View style={rule} />
    </View>
  );
}

const styles = StyleSheet.create({
  page: { paddingHorizontal: 24, paddingTop: 20, paddingBottom: 40, gap: 20 },
  or: { flexDirection: "row", alignItems: "center", gap: 12 },
});
