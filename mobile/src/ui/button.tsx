/*
 * dimmi's buttons. The small one sits in cards and sheets, as wide as its
 * label, with room around it to tap; the large one ends a form.
 */
import type { ReactNode } from "react";
import { ActivityIndicator, Pressable, StyleSheet, View } from "react-native";

import { Icon, type IconName } from "./icon";
import { Text } from "./text";
import { gradients, useColors } from "./theme";

interface Props {
  label: string;
  onPress: () => void;
  look?: "primary" | "secondary";
  icon?: IconName;
  mark?: ReactNode;
  busy?: boolean;
  disabled?: boolean;
  accessibilityLabel?: string;
}

function useLook(look: "primary" | "secondary") {
  const colors = useColors();

  return look === "primary"
    ? {
        face: { backgroundColor: "#009966", backgroundImage: gradients.primary, borderColor: "transparent" },
        ink: "#ffffff",
      }
    : { face: { backgroundColor: colors.card, borderColor: colors.border }, ink: colors.text };
}

export function SmallButton({ label, onPress, look = "secondary", icon, busy, disabled, accessibilityLabel }: Props) {
  const { face, ink } = useLook(look);

  return (
    <Pressable
      role="button"
      accessibilityLabel={accessibilityLabel ?? label}
      disabled={disabled || busy}
      onPress={onPress}
      hitSlop={6}
      style={({ pressed }) => [styles.small, face, { opacity: disabled ? 0.45 : pressed ? 0.75 : 1 }]}
    >
      {busy ? <ActivityIndicator size="small" color={ink} style={styles.spinner} /> : null}
      {icon && !busy ? <Icon name={icon} size={16} color={ink} /> : null}
      <Text size={14} weight={500} color={ink} numberOfLines={1}>
        {label}
      </Text>
    </Pressable>
  );
}

export function LargeButton({ label, onPress, look = "secondary", icon, mark, busy, disabled }: Props) {
  const { face, ink } = useLook(look);

  return (
    <Pressable
      role="button"
      accessibilityLabel={label}
      disabled={disabled || busy}
      onPress={onPress}
      style={({ pressed }) => [styles.large, face, { opacity: disabled ? 0.45 : pressed ? 0.8 : 1 }]}
    >
      {busy ? (
        <ActivityIndicator size="small" color={ink} />
      ) : (
        (mark ?? (icon ? <Icon name={icon} size={20} color={ink} /> : null))
      )}
      <Text weight={500} color={ink}>
        {label}
      </Text>
    </Pressable>
  );
}

/*
 * IconButton is an icon alone in a 44 point target.
 */
export function IconButton({
  icon,
  label,
  onPress,
  size = 22,
  color = "icon",
  disabled,
}: {
  icon: IconName;
  label: string;
  onPress: () => void;
  size?: number;
  color?: string;
  disabled?: boolean;
}) {
  return (
    <Pressable
      role="button"
      accessibilityLabel={label}
      disabled={disabled}
      onPress={onPress}
      style={({ pressed }) => [styles.icon, { opacity: disabled ? 0.35 : pressed ? 0.5 : 1 }]}
    >
      <Icon name={icon} size={size} color={color} />
    </Pressable>
  );
}

/*
 * SendButton is the round one that sends what was written.
 */
export function SendButton({ onPress, disabled, busy }: { onPress: () => void; disabled?: boolean; busy?: boolean }) {
  return (
    <Pressable
      role="button"
      accessibilityLabel="Send"
      disabled={disabled || busy}
      onPress={onPress}
      hitSlop={5}
      style={({ pressed }) => ({ opacity: disabled ? 0.4 : pressed ? 0.8 : 1 })}
    >
      <View style={[styles.send, { backgroundColor: "#009966", backgroundImage: gradients.primary }]}>
        {busy ? (
          <ActivityIndicator size="small" color="#ffffff" />
        ) : (
          <Icon name="arrow-up-line" size={20} color="#ffffff" />
        )}
      </View>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  small: {
    height: 32,
    paddingHorizontal: 10,
    borderRadius: 8,
    borderWidth: 1,
    flexDirection: "row",
    alignItems: "center",
    gap: 5,
    boxShadow: "0 1px 2px rgba(0,0,0,0.05)",
  },
  spinner: { transform: [{ scale: 0.8 }] },
  large: {
    height: 44,
    borderRadius: 12,
    borderWidth: 1,
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "center",
    gap: 8,
    boxShadow: "0 1px 2px rgba(0,0,0,0.05)",
  },
  icon: { width: 44, height: 44, alignItems: "center", justifyContent: "center" },
  send: { width: 36, height: 36, borderRadius: 18, alignItems: "center", justifyContent: "center" },
});
