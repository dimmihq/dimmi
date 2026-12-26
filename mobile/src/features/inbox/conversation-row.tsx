import { memo } from "react";
import { Pressable, StyleSheet, View } from "react-native";
import Swipeable, { type SwipeableMethods } from "react-native-gesture-handler/ReanimatedSwipeable";

import { closeOrReopen, snoozeUntilTomorrow, wake } from "@/features/conversation/changes";
import type { Conversation } from "@/lib/api/inbox";
import { ago, dueOf, span } from "@/lib/time";
import { channelWord, customerName, priorityWords, subjectOf } from "@/lib/words";
import { Avatar } from "@/ui/avatar";
import { ChannelIcon } from "@/ui/channel-icon";
import { Chip } from "@/ui/chip";
import { Icon, type IconName } from "@/ui/icon";
import { Text } from "@/ui/text";
import { type ChipTone, useColors } from "@/ui/theme";

const priorityTones: Record<string, ChipTone> = { low: "neutral", medium: "blue", high: "orange", urgent: "orange" };

/*
 * timeOf is the one time a row shows: what is left of a running service
 * level clock, else how long the customer has waited, else when the last
 * message came.
 */
function timeOf(conversation: Conversation, now: number): { text: string; icon?: IconName; color: string } {
  const open = conversation.status === "open";
  const due = open ? dueOf(conversation.sla_clock, now) : null;
  if (due) {
    return { text: due.short, icon: "alarm-line", color: { calm: "text2", soon: "soon", late: "red" }[due.tone] };
  }
  if (open && conversation.waiting_since) {
    return { text: `Waiting ${span(now - Date.parse(conversation.waiting_since))}`, icon: "time-line", color: "text2" };
  }

  return { text: ago(conversation.last_message_at, now), color: "text3" };
}

function SwipeAction({
  icon,
  label,
  back,
  onPress,
}: {
  icon: IconName;
  label: string;
  back: string;
  onPress: () => void;
}) {
  return (
    <Pressable
      role="button"
      accessibilityLabel={label}
      onPress={onPress}
      style={[styles.action, { backgroundColor: back }]}
    >
      <Icon name={icon} color="#ffffff" />
      <Text size={13} weight={500} color="#ffffff">
        {label}
      </Text>
    </Pressable>
  );
}

function Actions({
  workspace,
  conversation,
  row,
}: {
  workspace: string;
  conversation: Conversation;
  row: SwipeableMethods;
}) {
  const snoozed = conversation.status === "snoozed";
  const act = (run: (workspace: string, conversation: Conversation) => Promise<void>) => () => {
    row.close();
    void run(workspace, conversation);
  };

  return (
    <View style={styles.actions}>
      <SwipeAction
        icon="alarm-line"
        label={snoozed ? "Wake" : "Snooze"}
        back="#737373"
        onPress={act(snoozed ? wake : snoozeUntilTomorrow)}
      />
      <SwipeAction
        icon="check-line"
        label={conversation.status === "closed" ? "Reopen" : "Close"}
        back="#007a55"
        onPress={act(closeOrReopen)}
      />
    </View>
  );
}

interface Props {
  workspace: string;
  conversation: Conversation;
  now: number;
  onOpen: (id: string) => void;
}

/*
 * ConversationRow is a conversation in the list: who wrote and from where,
 * what about, and what a teammate wants to know before opening it.
 */
export const ConversationRow = memo(function ConversationRow({ workspace, conversation, now, onOpen }: Props) {
  const colors = useColors();
  const name = customerName(conversation.contact);
  const time = timeOf(conversation, now);
  const priority = conversation.priority;

  return (
    <Swipeable
      friction={1.6}
      rightThreshold={50}
      overshootRight={false}
      renderRightActions={(_progress, _translation, row) => (
        <Actions workspace={workspace} conversation={conversation} row={row} />
      )}
    >
      <Pressable
        role="button"
        accessibilityLabel={`${conversation.unread ? "Unread. " : ""}${name}. ${subjectOf(conversation)}. ${time.text}`}
        accessibilityActions={[
          { name: "close", label: conversation.status === "closed" ? "Reopen" : "Close" },
          { name: "snooze", label: conversation.status === "snoozed" ? "Wake" : "Snooze until tomorrow" },
        ]}
        onAccessibilityAction={({ nativeEvent }) => {
          const snoozing = conversation.status === "snoozed" ? wake : snoozeUntilTomorrow;
          void (nativeEvent.actionName === "close" ? closeOrReopen : snoozing)(workspace, conversation);
        }}
        onPress={() => onOpen(conversation.id)}
        style={({ pressed }) => [styles.row, { backgroundColor: pressed ? colors.fill : colors.ground }]}
      >
        <Avatar name={name} url={conversation.contact.avatar_url} />
        <View style={styles.main}>
          <View style={styles.line}>
            <Text weight={500} numberOfLines={1} style={styles.grow}>
              {name}
              {conversation.company ? <Text color="text3">{`  ${conversation.company.name}`}</Text> : null}
            </Text>
            {conversation.unread ? <View style={[styles.unread, { backgroundColor: colors.unread }]} /> : null}
            <View style={styles.meta}>
              {time.icon ? <Icon name={time.icon} size={15} color={time.color} /> : null}
              <Text size={13} weight={500} color={time.color}>
                {time.text}
              </Text>
            </View>
          </View>
          <Text size={15} weight={conversation.unread ? 500 : 400} numberOfLines={1}>
            {subjectOf(conversation)}
          </Text>
          <View style={[styles.line, styles.facts]}>
            <View style={styles.meta}>
              <ChannelIcon channel={conversation.channel} />
              <Text size={13} weight={500} color="text2">
                {channelWord(conversation.channel)}
              </Text>
            </View>
            {conversation.ticket ? (
              <View style={styles.meta}>
                <Icon name="coupon-3-line" size={15} color="text2" />
                <Text size={13} weight={500} color="text2">
                  {conversation.ticket.reference}
                </Text>
              </View>
            ) : null}
            {priority === "none" ? null : <Chip label={priorityWords[priority]} tone={priorityTones[priority]} />}
            <View style={styles.grow} />
            {conversation.assignee ? (
              <Avatar name={conversation.assignee.name} url={conversation.assignee.avatar_url} size={20} />
            ) : null}
          </View>
        </View>
      </Pressable>
    </Swipeable>
  );
});

const styles = StyleSheet.create({
  row: { flexDirection: "row", alignItems: "flex-start", gap: 12, paddingHorizontal: 16, paddingVertical: 11 },
  main: { flex: 1, minWidth: 0, gap: 3 },
  line: { flexDirection: "row", alignItems: "center", gap: 8 },
  facts: { gap: 10, minHeight: 22 },
  grow: { flex: 1, minWidth: 0 },
  meta: { flexDirection: "row", alignItems: "center", gap: 4 },
  unread: { width: 8, height: 8, borderRadius: 4 },
  actions: { flexDirection: "row" },
  action: { width: 84, alignItems: "center", justifyContent: "center", gap: 4 },
});
