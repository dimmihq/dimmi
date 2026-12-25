import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useLocalSearchParams, useRouter } from "expo-router";
import { ActivityIndicator, StyleSheet, View } from "react-native";

import { assigneeChoices, priorityChoices } from "@/features/choices";
import { change, changeStatus, closeOrReopen, wake } from "@/features/conversation/changes";
import { messageOf } from "@/lib/api/client";
import {
  type Conversation,
  clocksQuery,
  conversationQuery,
  inboxKeys,
  type Priority,
  snoozeChoicesQuery,
} from "@/lib/api/inbox";
import { conversationTicketQuery, makeTicket, ticketKeys, ticketTypesQuery } from "@/lib/api/tickets";
import { membersQuery } from "@/lib/api/workspace";
import { openPicker } from "@/lib/picker";
import { useSession } from "@/lib/session";
import { nextClock } from "@/lib/time";
import { showToast } from "@/lib/toast";
import { channelWord, customerName, priorityWords } from "@/lib/words";
import { Avatar, NoAvatar } from "@/ui/avatar";
import { SmallButton } from "@/ui/button";
import { Group, Row, TwoLines } from "@/ui/group";
import { Sheet } from "@/ui/sheet";
import { SLARow } from "@/ui/sla-row";

/*
 * TicketButton opens the conversation's ticket, or makes one, asking for
 * the type when the workspace has several. A workspace without ticket
 * types has no button.
 */
function TicketButton({ workspace, conversation }: { workspace: string; conversation: string }) {
  const router = useRouter();
  const client = useQueryClient();
  const { data: types } = useQuery(ticketTypesQuery(workspace));
  const { data: ticket, isPending } = useQuery(conversationTicketQuery(workspace, conversation));
  const usable = (types ?? []).filter((type) => type.kind === "customer" && type.archived_at === null);
  const show = (id: string) => {
    router.back();
    router.push({ pathname: "/ticket/[id]", params: { id } });
  };
  const make = useMutation({
    mutationFn: (type: string) => makeTicket(workspace, conversation, type),
    onSuccess: (made) => {
      void client.invalidateQueries({ queryKey: ticketKeys.all(workspace) });
      void client.invalidateQueries({ queryKey: inboxKeys.lists(workspace) });
      show(made.id);
    },
    onError: (error) => showToast(messageOf(error)),
  });
  if (ticket) {
    return <SmallButton icon="coupon-3-line" label={ticket.reference} onPress={() => show(ticket.id)} />;
  }
  const [only] = usable;
  if (!only) {
    return null;
  }

  return (
    <SmallButton
      icon="coupon-3-line"
      label="Ticket"
      accessibilityLabel="Make a ticket"
      busy={make.isPending}
      disabled={isPending}
      onPress={() =>
        usable.length === 1
          ? make.mutate(only.id)
          : openPicker({
              title: "Make a ticket",
              choices: usable.map((type) => ({ key: type.id, label: type.name })),
              onPick: (type) => make.mutate(type),
            })
      }
    />
  );
}

function StatusButtons({ workspace, conversation }: { workspace: string; conversation: Conversation }) {
  const router = useRouter();
  const { data: snoozes } = useQuery(snoozeChoicesQuery(workspace, conversation.id));
  const leave = () => router.dismissTo("/inbox");
  const snooze = () =>
    openPicker({
      title: "Snooze until",
      choices: (snoozes ?? []).map((choice) => ({
        key: choice.key,
        label: choice.label,
        detail: new Date(choice.until).toLocaleString(undefined, {
          weekday: "short",
          day: "numeric",
          month: "short",
          hour: "numeric",
          minute: "2-digit",
        }),
      })),
      onPick: (key) => {
        const label = snoozes?.find((choice) => choice.key === key)?.label ?? "";
        leave();
        void changeStatus(workspace, conversation, { status: "snoozed", snooze_option: key }, `Snoozed: ${label}`);
      },
    });

  return (
    <View style={styles.buttons}>
      <SmallButton
        icon="check-line"
        label={conversation.status === "closed" ? "Reopen" : "Close"}
        onPress={() => {
          if (conversation.status !== "closed") {
            leave();
          }
          void closeOrReopen(workspace, conversation);
        }}
      />
      <SmallButton
        icon="alarm-line"
        label={conversation.status === "snoozed" ? "Wake" : "Snooze"}
        onPress={() => (conversation.status === "snoozed" ? void wake(workspace, conversation) : snooze())}
      />
      <TicketButton workspace={workspace} conversation={conversation.id} />
    </View>
  );
}

/*
 * DetailsScreen is what a teammate checks or changes about a conversation
 * besides answering it.
 */
export default function DetailsScreen() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const { workspace: current } = useSession();
  const workspace = current ?? "";
  const { data: conversation } = useQuery(conversationQuery(workspace, id));
  const { data: members } = useQuery(membersQuery(workspace));
  const { data: clocks } = useQuery(clocksQuery(workspace, id));
  if (!conversation) {
    return (
      <Sheet title="Details">
        <ActivityIndicator style={styles.loading} />
      </Sheet>
    );
  }
  const { contact, assignee, priority } = conversation;
  const name = customerName(contact);
  const pickAssignee = () =>
    openPicker({
      title: "Assignee",
      choices: assigneeChoices(members, assignee?.id ?? null),
      onPick: (key) => {
        const member = members?.find((m) => m.id === key);
        void change(
          workspace,
          id,
          { assignee_id: member?.id ?? null },
          { assignee: member ? { id: member.id, name: member.user.name, avatar_url: member.user.avatar_url } : null },
        );
      },
    });
  const pickPriority = () =>
    openPicker({
      title: "Priority",
      choices: priorityChoices(priority),
      onPick: (key) => void change(workspace, id, { priority: key as Priority }, { priority: key as Priority }),
    });

  return (
    <Sheet title="Details">
      <Group>
        <Row height={72}>
          <Avatar name={name} url={contact.avatar_url} size={44} />
          <TwoLines
            title={name}
            detail={[contact.name ? contact.email : null, conversation.company?.name].filter(Boolean).join(" · ")}
          />
        </Row>
      </Group>
      <StatusButtons workspace={workspace} conversation={conversation} />
      <Group>
        <SLARow clock={nextClock(clocks)} />
        <Row
          label="Assignee"
          value={assignee?.name ?? "Nobody"}
          onPress={pickAssignee}
          end={assignee ? <Avatar name={assignee.name} url={assignee.avatar_url} size={24} /> : <NoAvatar />}
        />
        <Row label="Priority" value={priorityWords[priority]} onPress={pickPriority} />
        <Row label="Channel" value={channelWord(conversation.channel)} />
      </Group>
    </Sheet>
  );
}

const styles = StyleSheet.create({
  loading: { paddingVertical: 60 },
  buttons: { flexDirection: "row", gap: 8, marginTop: 12, marginBottom: 20 },
});
