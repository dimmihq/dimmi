import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useLocalSearchParams, useRouter } from "expo-router";
import { ActivityIndicator, ScrollView, StyleSheet, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import { assigneeChoices, priorityChoices } from "@/features/choices";
import { MarkdownText } from "@/features/conversation/markdown-text";
import { messageOf } from "@/lib/api/client";
import { conversationQuery, inboxKeys, type Priority } from "@/lib/api/inbox";
import {
  type TicketChange,
  ticketKeys,
  ticketQuery,
  ticketStatesQuery,
  ticketTypesQuery,
  updateTicket,
} from "@/lib/api/tickets";
import { membersQuery } from "@/lib/api/workspace";
import { openPicker } from "@/lib/picker";
import { useSession } from "@/lib/session";
import { nextClock } from "@/lib/time";
import { showToast } from "@/lib/toast";
import { customerName, groupTones, priorityWords, subjectOf } from "@/lib/words";
import { Avatar, NoAvatar } from "@/ui/avatar";
import { NavBar } from "@/ui/bars";
import { IconButton } from "@/ui/button";
import { Chip } from "@/ui/chip";
import { Group, GroupTitle, Row, TwoLines } from "@/ui/group";
import { SLARow } from "@/ui/sla-row";
import { Text } from "@/ui/text";
import { useColors } from "@/ui/theme";
import { TicketIcon } from "@/ui/ticket-icon";

export default function TicketScreen() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const router = useRouter();
  const client = useQueryClient();
  const colors = useColors();
  const { bottom } = useSafeAreaInsets();
  const { workspace: current } = useSession();
  const workspace = current ?? "";
  const { data: ticket, error } = useQuery(ticketQuery(workspace, id));
  const { data: members } = useQuery(membersQuery(workspace));
  const { data: states } = useQuery(ticketStatesQuery(workspace));
  const { data: types } = useQuery(ticketTypesQuery(workspace));
  const about = ticket?.conversation_id ?? "";
  const { data: conversation } = useQuery({ ...conversationQuery(workspace, about), enabled: about !== "" });
  const change = useMutation({
    mutationFn: async (changes: TicketChange) => (ticket ? updateTicket(workspace, ticket, changes) : null),
    onSuccess: (saved) => saved && client.setQueryData(ticketKeys.one(workspace, id), { ...ticket, ...saved }),
    onError: (failure) => showToast(messageOf(failure)),
    onSettled: () => {
      void client.invalidateQueries({ queryKey: ticketKeys.all(workspace) });
      void client.invalidateQueries({ queryKey: inboxKeys.lists(workspace) });
    },
  });

  if (!ticket) {
    return (
      <View style={styles.screen}>
        <NavBar />
        {error ? (
          <Text color="text2" style={styles.problem}>
            {messageOf(error)}
          </Text>
        ) : (
          <ActivityIndicator color={colors.text3} style={styles.problem} />
        )}
      </View>
    );
  }
  const assignee = members?.find((m) => m.id === ticket.assignee_id);
  const usable = types?.find((type) => type.id === ticket.type_id)?.state_ids ?? [];
  const pickState = () =>
    openPicker({
      title: "State",
      choices: (states ?? [])
        .filter((state) => usable.includes(state.id) || state.id === ticket.state.id)
        .map((state) => ({
          key: state.id,
          label: state.name,
          selected: state.id === ticket.state.id,
        })),
      onPick: (state) => change.mutate({ state_id: state }),
    });
  const pickAssignee = () =>
    openPicker({
      title: "Assignee",
      choices: assigneeChoices(members, ticket.assignee_id),
      onPick: (member) => change.mutate({ assignee_id: member || null }),
    });
  const pickPriority = () =>
    openPicker({
      title: "Priority",
      choices: priorityChoices(ticket.priority),
      onPick: (priority) => change.mutate({ priority: priority as Priority }),
    });

  return (
    <View style={styles.screen}>
      <NavBar
        right={
          about ? (
            <IconButton
              icon="sparkling-2-line"
              label="Ask Operator"
              onPress={() => router.push({ pathname: "/operator/[id]", params: { id: about } })}
            />
          ) : null
        }
      >
        <Text weight={500}>{ticket.reference}</Text>
      </NavBar>
      <ScrollView contentContainerStyle={[styles.page, { paddingBottom: bottom + 24 }]}>
        <View style={styles.head}>
          <View style={styles.type}>
            <TicketIcon type={ticket.type} />
            <Text size={15} color="text2">
              {ticket.type.name}
            </Text>
          </View>
          <Text role="heading" size={24} weight={600}>
            {ticket.title}
          </Text>
          {ticket.description ? <MarkdownText source={ticket.description} color="text2" /> : null}
        </View>
        <Group>
          <SLARow clock={nextClock(ticket.sla_clocks)} />
          <Row
            label="State"
            accessibilityLabel={`State, ${ticket.state.name}`}
            onPress={pickState}
            end={<Chip label={ticket.state.name} tone={groupTones[ticket.state.group]} />}
          />
          <Row
            label="Assignee"
            value={assignee?.user.name ?? "Nobody"}
            onPress={pickAssignee}
            end={
              assignee ? <Avatar name={assignee.user.name} url={assignee.user.avatar_url} size={24} /> : <NoAvatar />
            }
          />
          <Row label="Priority" value={priorityWords[ticket.priority]} onPress={pickPriority} />
        </Group>
        {conversation ? (
          <View>
            <GroupTitle>Conversation</GroupTitle>
            <Group>
              <Row
                height={64}
                accessibilityLabel={`Open the conversation with ${customerName(conversation.contact)}`}
                onPress={() => router.push({ pathname: "/conversation/[id]", params: { id: conversation.id } })}
              >
                <Avatar name={customerName(conversation.contact)} url={conversation.contact.avatar_url} />
                <TwoLines title={customerName(conversation.contact)} detail={subjectOf(conversation)} />
              </Row>
            </Group>
          </View>
        ) : null}
      </ScrollView>
    </View>
  );
}

const styles = StyleSheet.create({
  screen: { flex: 1 },
  problem: { paddingTop: 90, paddingHorizontal: 40, textAlign: "center" },
  page: { paddingHorizontal: 16, paddingTop: 20 },
  head: { paddingHorizontal: 4, gap: 8, marginBottom: 20 },
  type: { flexDirection: "row", alignItems: "center", gap: 8 },
});
