import { memo } from "react";
import { Pressable, StyleSheet, View } from "react-native";

import type { Ticket } from "@/lib/api/tickets";
import type { Member } from "@/lib/api/workspace";
import { ago } from "@/lib/time";
import { groupTones } from "@/lib/words";
import { Avatar } from "@/ui/avatar";
import { Chip } from "@/ui/chip";
import { Text } from "@/ui/text";
import { useColors } from "@/ui/theme";
import { TicketIcon } from "@/ui/ticket-icon";

interface Props {
  ticket: Ticket;
  assignee?: Member;
  now: number;
  onOpen: (id: string) => void;
}

export const TicketRow = memo(function TicketRow({ ticket, assignee, now, onOpen }: Props) {
  const colors = useColors();

  return (
    <Pressable
      role="button"
      accessibilityLabel={`${ticket.reference}. ${ticket.title}. ${ticket.state.name}`}
      onPress={() => onOpen(ticket.id)}
      style={({ pressed }) => [styles.row, { backgroundColor: pressed ? colors.fill : colors.ground }]}
    >
      <TicketIcon type={ticket.type} />
      <View style={styles.main}>
        <View style={styles.line}>
          <Text weight={500} numberOfLines={1} style={styles.grow}>
            {ticket.title}
          </Text>
          <Text size={13} weight={500} color="text3">
            {ago(ticket.updated_at, now)}
          </Text>
        </View>
        <View style={styles.line}>
          <Chip label={ticket.state.name} tone={groupTones[ticket.state.group]} />
          <Text size={14} color="text2" numberOfLines={1} style={styles.grow}>
            {ticket.reference} · {ticket.type.name}
          </Text>
          {assignee ? <Avatar name={assignee.user.name} url={assignee.user.avatar_url} size={20} /> : null}
        </View>
      </View>
    </Pressable>
  );
});

const styles = StyleSheet.create({
  row: { flexDirection: "row", alignItems: "flex-start", gap: 12, paddingHorizontal: 16, paddingVertical: 12 },
  main: { flex: 1, minWidth: 0, gap: 5 },
  line: { flexDirection: "row", alignItems: "center", gap: 8 },
  grow: { flex: 1, minWidth: 0 },
});
