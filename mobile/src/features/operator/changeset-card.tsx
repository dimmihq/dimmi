import { useState } from "react";
import { StyleSheet, View } from "react-native";

import { messageOf } from "@/lib/api/client";
import type { ChangesetStatus, Decision, OperatorChangeset } from "@/lib/api/operator";
import { showToast } from "@/lib/toast";
import { SmallButton } from "@/ui/button";
import { Chip } from "@/ui/chip";
import { Icon } from "@/ui/icon";
import { Text } from "@/ui/text";
import { type ChipTone, useColors } from "@/ui/theme";

const standings: Record<ChangesetStatus, { label: string; tone: ChipTone }> = {
  pending: { label: "Waiting for you", tone: "blue" },
  applied: { label: "Applied", tone: "lime" },
  declined: { label: "Declined", tone: "neutral" },
  reverted: { label: "Undone", tone: "neutral" },
  failed: { label: "Failed", tone: "orange" },
};

/*
 * ChangesetCard is a set of changes Operator proposes. Nothing changes
 * until the person applies it, and it can be undone after.
 */
export function ChangesetCard({
  changeset,
  onDecide,
}: {
  changeset: OperatorChangeset;
  onDecide: (id: string, decision: Decision) => Promise<void>;
}) {
  const colors = useColors();
  const [deciding, setDeciding] = useState<Decision | null>(null);
  const standing = standings[changeset.status];
  const decide = (decision: Decision) => {
    setDeciding(decision);
    onDecide(changeset.id, decision)
      .catch((error) => showToast(messageOf(error)))
      .finally(() => setDeciding(null));
  };

  return (
    <View style={[styles.card, { backgroundColor: colors.card, borderColor: colors.border }]}>
      <View style={styles.head}>
        <View style={[styles.mark, { borderColor: colors.border, backgroundColor: colors.ground }]}>
          <Icon name="price-tag-3-line" size={18} color="text2" />
        </View>
        <View style={styles.grow}>
          <Text size={15} weight={500}>
            {changeset.title}
          </Text>
          {changeset.operations.map((operation, at) => (
            // biome-ignore lint/suspicious/noArrayIndexKey: a changeset's operations never reorder.
            <Text key={at} size={14} color="text2">
              {operation.label}
            </Text>
          ))}
        </View>
      </View>
      <View style={styles.row}>
        <Chip label={standing.label} tone={standing.tone} />
      </View>
      {changeset.error ? (
        <Text size={14} color="red">
          {changeset.error}
        </Text>
      ) : null}
      {changeset.status === "pending" ? (
        <View style={styles.row}>
          <SmallButton
            look="primary"
            label="Apply"
            busy={deciding === "applications"}
            disabled={deciding !== null}
            onPress={() => decide("applications")}
          />
          <SmallButton label="Decline" disabled={deciding !== null} onPress={() => decide("declines")} />
        </View>
      ) : null}
      {changeset.status === "applied" ? (
        <View style={styles.row}>
          <SmallButton label="Undo" busy={deciding !== null} onPress={() => decide("reversions")} />
        </View>
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  card: { borderRadius: 16, borderWidth: 1, padding: 14, gap: 12, boxShadow: "0 1px 2px rgba(0,0,0,0.05)" },
  head: { flexDirection: "row", alignItems: "flex-start", gap: 12 },
  mark: { width: 36, height: 36, borderRadius: 10, borderWidth: 1, alignItems: "center", justifyContent: "center" },
  grow: { flex: 1, minWidth: 0 },
  row: { flexDirection: "row", gap: 8 },
});
