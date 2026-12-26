import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
import { useIsFocused, useRouter } from "expo-router";
import { useRef } from "react";
import { ScrollView, type ScrollViewInstance, StyleSheet, View } from "react-native";
import { KeyboardAvoidingView } from "react-native-keyboard-controller";

import { AskBar, Turns } from "@/features/operator/chat";
import { AIPermission } from "@/features/operator/permission";
import { type Operator, useOperator } from "@/features/operator/use-operator";
import { conversationsQuery, countsQuery } from "@/lib/api/inbox";
import { operatorSettingsQuery } from "@/lib/api/operator";
import { useSession } from "@/lib/session";
import { span } from "@/lib/time";
import { useNow } from "@/lib/use-now";
import { customerName, subjectOf } from "@/lib/words";
import { Avatar } from "@/ui/avatar";
import { TitleBar } from "@/ui/bars";
import { IconButton } from "@/ui/button";
import { Group, GroupTitle, Row, TwoLines } from "@/ui/group";
import { Text } from "@/ui/text";

/*
 * Waiting lists who has waited longest, to go straight to them.
 */
function Waiting({ workspace }: { workspace: string }) {
  const router = useRouter();
  const now = useNow();
  const { data } = useInfiniteQuery(
    conversationsQuery(workspace, { view: "all", status: "open", sort: "waiting_since" }),
  );
  const waiting = (data?.pages[0]?.data ?? []).filter((c) => c.waiting_since).slice(0, 3);
  if (waiting.length === 0) {
    return null;
  }

  return (
    <View>
      <GroupTitle>Waiting on an answer</GroupTitle>
      <Group inset={64}>
        {waiting.map((conversation) => (
          <Row
            key={conversation.id}
            height={64}
            chevron={false}
            accessibilityLabel={`${customerName(conversation.contact)}, ${subjectOf(conversation)}`}
            onPress={() => router.push({ pathname: "/conversation/[id]", params: { id: conversation.id } })}
            end={
              <Text size={13} weight={500} color="text3">
                {span(now - Date.parse(conversation.waiting_since ?? ""))}
              </Text>
            }
          >
            <Avatar name={customerName(conversation.contact)} url={conversation.contact.avatar_url} />
            <TwoLines title={customerName(conversation.contact)} detail={subjectOf(conversation)} />
          </Row>
        ))}
      </Group>
    </View>
  );
}

/*
 * Start is what the screen offers before the first question.
 */
function Start({ workspace, operator }: { workspace: string; operator: Operator }) {
  const { data: counts } = useQuery(countsQuery(workspace));
  const open = counts?.views.all.open ?? 0;

  return (
    <>
      <Text color="text2">
        {open === 0
          ? "No conversations are open."
          : `${open} ${open === 1 ? "conversation is" : "conversations are"} open.`}{" "}
        Customers never see this chat.
      </Text>
      <Waiting workspace={workspace} />
      <GroupTitle>Ask about your work</GroupTitle>
      <Group inset={48}>
        {(
          [
            ["file-list-3-line", "What needs me today?"],
            ["time-line", "Who has waited longest?"],
            ["bug-line", "Which bugs are open?"],
          ] as const
        ).map(([icon, question]) => (
          <Row key={question} icon={icon} height={48} label={question} onPress={() => operator.ask(question)} />
        ))}
      </Group>
      {operator.failure ? (
        <Text role="alert" size={15} color="red" style={styles.failure}>
          {operator.failure}
        </Text>
      ) : null}
    </>
  );
}

export default function OperatorScreen() {
  const { workspace: current } = useSession();
  const workspace = current ?? "";
  // The tab is drawn before anyone opens it, and asking for the chat starts one.
  const operator = useOperator(workspace, null, useIsFocused());
  const { data: settings } = useQuery(operatorSettingsQuery(workspace));
  const scroll = useRef<ScrollViewInstance>(null);
  const started = (operator.thread?.messages.length ?? 0) > 0 || operator.live !== null;
  const off = settings?.enabled === false;

  return (
    <View style={styles.fill}>
      <TitleBar
        title="Operator"
        right={
          started ? (
            <IconButton icon="edit-box-line" size={21} label="New chat" onPress={() => void operator.fresh()} />
          ) : null
        }
      />
      <KeyboardAvoidingView behavior="padding" automaticOffset style={styles.fill}>
        <ScrollView
          ref={scroll}
          style={styles.fill}
          contentContainerStyle={styles.page}
          keyboardDismissMode="interactive"
          keyboardShouldPersistTaps="handled"
          onContentSizeChange={() => started && scroll.current?.scrollToEnd({ animated: true })}
        >
          {off ? (
            <Text color="text2">
              Operator is turned off in this workspace. An admin can turn it on in the dashboard.
            </Text>
          ) : !operator.allowed ? (
            <AIPermission />
          ) : started ? (
            <Turns operator={operator} />
          ) : (
            <Start workspace={workspace} operator={operator} />
          )}
        </ScrollView>
        {off || !operator.allowed ? null : <AskBar operator={operator} bottom={0} />}
      </KeyboardAvoidingView>
    </View>
  );
}

const styles = StyleSheet.create({
  fill: { flex: 1 },
  page: { padding: 16, paddingTop: 6 },
  failure: { marginTop: 16 },
});
