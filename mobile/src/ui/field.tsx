import type { ComponentRef, Ref } from "react";
import { StyleSheet, TextInput, type TextInputProps, View } from "react-native";

import { Icon } from "./icon";
import { font, Text } from "./text";
import { useColors, useScheme } from "./theme";

interface Props extends Omit<TextInputProps, "value"> {
  label: string;
  error?: string;
  ref?: Ref<ComponentRef<typeof TextInput>>;
}

/*
 * Field is a labeled input, with what is wrong under it. The phone keeps
 * the text and only reports it: sent back in on every letter, it can
 * overwrite the ones typed since.
 */
export function Field({ label, error, style, ...input }: Props) {
  const colors = useColors();
  const scheme = useScheme();

  return (
    <View>
      <Text size={15} weight={500} color="text2" style={styles.label}>
        {label}
      </Text>
      <TextInput
        accessibilityLabel={label}
        placeholderTextColor={colors.text3}
        selectionColor={colors.accent}
        keyboardAppearance={scheme}
        maxFontSizeMultiplier={1.4}
        {...input}
        style={[
          font(16),
          styles.input,
          { backgroundColor: colors.fill, color: colors.text, borderColor: error ? colors.red : "transparent" },
          style,
        ]}
      />
      {error ? (
        <Text role="alert" size={14} color="red" style={styles.error}>
          {error}
        </Text>
      ) : null}
    </View>
  );
}

/*
 * SearchField narrows the list under it.
 */
export function SearchField({
  label,
  start,
  onChange,
  autoFocus,
}: {
  label: string;
  start?: string;
  onChange: (text: string) => void;
  autoFocus?: boolean;
}) {
  const colors = useColors();
  const scheme = useScheme();

  return (
    <View style={[styles.search, { backgroundColor: colors.fill }]}>
      <Icon name="search-line" size={20} color="text2" />
      <TextInput
        accessibilityLabel={label}
        placeholder={label}
        placeholderTextColor={colors.text2}
        selectionColor={colors.accent}
        keyboardAppearance={scheme}
        maxFontSizeMultiplier={1.4}
        defaultValue={start}
        onChangeText={onChange}
        autoFocus={autoFocus}
        autoCapitalize="none"
        autoCorrect={false}
        returnKeyType="search"
        clearButtonMode="while-editing"
        style={[font(16), styles.searchInput, { color: colors.text }]}
      />
    </View>
  );
}

const styles = StyleSheet.create({
  label: { marginBottom: 6 },
  input: {
    height: 48,
    borderRadius: 12,
    borderWidth: 1,
    paddingHorizontal: 14,
    lineHeight: undefined,
    outlineWidth: 0,
  },
  error: { marginTop: 6 },
  search: { height: 44, borderRadius: 10, flexDirection: "row", alignItems: "center", gap: 8, paddingHorizontal: 12 },
  searchInput: { flex: 1, height: 44, lineHeight: undefined, padding: 0, outlineWidth: 0 },
});
