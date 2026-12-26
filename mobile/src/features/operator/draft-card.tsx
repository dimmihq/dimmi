import type { ReactNode } from "react";
import { StyleSheet, View } from "react-native";

import { IconButton, SmallButton } from "@/ui/button";
import { Icon } from "@/ui/icon";
import { Text } from "@/ui/text";
import { useColors } from "@/ui/theme";

/*
 * DraftCard shows a reply Operator drafted. Nothing in it reaches the
 * customer: it goes into the composer, to be read and sent by a person.
 */
export function DraftCard({
  text,
  onUse,
  onReport,
  end,
}: {
  text: string | null;
  onUse: () => void;
  onReport?: () => void;
  end?: ReactNode;
}) {
  const colors = useColors();

  return (
    <View style={[styles.card, { backgroundColor: colors.card, borderColor: colors.border }]}>
      <View style={[styles.head, { borderBottomColor: colors.line, paddingRight: end ? 0 : 14 }]}>
        <Icon name="reply-line" size={16} color="text2" />
        <Text size={14} weight={500} style={styles.grow}>
          Reply draft
        </Text>
        <Text size={13} color="text3">
          Not sent
        </Text>
        {end}
      </View>
      {text === null ? (
        <Text role="status" size={15} color="text2" style={styles.words}>
          Operator is drafting a reply…
        </Text>
      ) : (
        <>
          <Text selectable size={15} style={styles.words}>
            {text}
          </Text>
          <View style={styles.foot}>
            <SmallButton look="primary" icon="reply-line" label="Use in reply" onPress={onUse} />
            {onReport ? (
              <IconButton icon="flag-line" size={17} color="text3" label="Report this draft" onPress={onReport} />
            ) : null}
          </View>
        </>
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  card: { borderRadius: 16, borderWidth: 1, overflow: "hidden", boxShadow: "0 1px 2px rgba(0,0,0,0.05)" },
  head: {
    height: 44,
    flexDirection: "row",
    alignItems: "center",
    gap: 8,
    paddingLeft: 14,
    borderBottomWidth: StyleSheet.hairlineWidth,
  },
  grow: { flex: 1 },
  words: { paddingHorizontal: 14, paddingVertical: 12 },
  foot: {
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-between",
    paddingLeft: 14,
    paddingBottom: 8,
  },
});
