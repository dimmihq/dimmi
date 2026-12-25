/*
 * Grouped rows, the way settings and details list things on a phone: a
 * card of rows split by hairlines that start where the words do.
 */
import { Children, Fragment, type ReactNode } from "react";
import { Pressable, StyleSheet, View } from "react-native";

import { Icon, type IconName } from "./icon";
import { Text } from "./text";
import { useColors } from "./theme";

export function Group({ children, inset = 16 }: { children: ReactNode; inset?: number }) {
  const { card, line } = useColors();
  const rows = Children.toArray(children);

  return (
    <View style={[styles.group, { backgroundColor: card }]}>
      {rows.map((row, at) => (
        // biome-ignore lint/suspicious/noArrayIndexKey: rows are drawn in place and never reorder.
        <Fragment key={at}>
          {at > 0 ? (
            <View style={{ height: StyleSheet.hairlineWidth, marginLeft: inset, backgroundColor: line }} />
          ) : null}
          {row}
        </Fragment>
      ))}
    </View>
  );
}

interface RowProps {
  children?: ReactNode;
  icon?: IconName;
  label?: string;
  labelColor?: string;
  end?: ReactNode;
  value?: string;
  onPress?: () => void;
  chevron?: boolean;
  height?: number;
  accessibilityLabel?: string;
  selected?: boolean;
}

export function Row({
  children,
  icon,
  label,
  labelColor = "text",
  end,
  value,
  onPress,
  chevron = onPress !== undefined,
  height = 52,
  accessibilityLabel,
  selected,
}: RowProps) {
  const { fill } = useColors();
  const inside = (
    <>
      {icon ? <Icon name={icon} size={21} color="text2" /> : null}
      {label ? (
        <Text color={labelColor} style={styles.label}>
          {label}
        </Text>
      ) : null}
      {children}
      {value ? (
        <Text color="text2" numberOfLines={1} style={styles.value}>
          {value}
        </Text>
      ) : null}
      {end}
      {chevron ? <Icon name="arrow-right-s-line" size={20} color="text3" /> : null}
    </>
  );
  if (!onPress) {
    return <View style={[styles.row, { minHeight: height }]}>{inside}</View>;
  }

  return (
    <Pressable
      role="button"
      accessibilityLabel={accessibilityLabel ?? (value ? `${label}, ${value}` : label)}
      accessibilityState={selected === undefined ? undefined : { selected }}
      onPress={onPress}
      style={({ pressed }) => [styles.row, { minHeight: height, backgroundColor: pressed ? fill : undefined }]}
    >
      {inside}
    </Pressable>
  );
}

/*
 * TwoLines is a row's name with what it is about under it.
 */
export function TwoLines({ title, detail }: { title: string; detail?: string | null }) {
  return (
    <View style={styles.two}>
      <Text weight={500} numberOfLines={1}>
        {title}
      </Text>
      {detail ? (
        <Text size={14} color="text2" numberOfLines={1}>
          {detail}
        </Text>
      ) : null}
    </View>
  );
}

export function GroupTitle({ children }: { children: string }) {
  return (
    <Text role="heading" size={15} weight={500} color="text2" style={styles.title}>
      {children}
    </Text>
  );
}

const styles = StyleSheet.create({
  group: { borderRadius: 12, overflow: "hidden", boxShadow: "0 1px 1px rgba(0,0,0,0.05)" },
  row: { flexDirection: "row", alignItems: "center", gap: 12, paddingLeft: 16, paddingRight: 12, paddingVertical: 8 },
  label: { flex: 1 },
  value: { maxWidth: "60%" },
  two: { flex: 1, minWidth: 0 },
  title: { marginTop: 24, marginHorizontal: 4, marginBottom: 8 },
});
