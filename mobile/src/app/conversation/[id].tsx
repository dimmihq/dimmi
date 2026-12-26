import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
import { useLocalSearchParams, useRouter } from "expo-router";
import { useEffect } from "react";
import { ActivityIndicator, FlatList, Pressable, StyleSheet, View } from "react-native";
import { KeyboardAvoidingView } from "react-native-keyboard-controller";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import { Entry, OnItsWay } from "@/features/conversation/bubble";
import { Composer } from "@/features/conversation/composer";
import { type Composing, compose, useComposing, useStoredDraft, write } from "@/features/conversation/composing";
import { DraftCard } from "@/features/operator/draft-card";
import { AIPermission } from "@/features/operator/permission";
import { useReplyDraft } from "@/features/operator/use-reply-draft";
import { messageOf } from "@/lib/api/client";
import { type Conversation, conversationQuery, inboxKeys, markRead, messagesQuery } from "@/lib/api/inbox";
import { newestFirst } from "@/lib/messages";
import { queryClient } from "@/lib/query";
import { apply, catchUp, nextMutation, useChannel } from "@/lib/realtime";
import { useSession } from "@/lib/session";
import { channelWord, customerName, subjectOf } from "@/lib/words";
import { NavBar } from "@/ui/bars";
import { IconButton } from "@/ui/button";
import { Text } from "@/ui/text";
import { useColors } from "@/ui/theme";

/*
 * useMarkRead marks the conversation read while it is on screen, also
 * when more arrives.
 */
function useMarkRead(workspace: string, conversation: Conversation | undefined) {
  const id = conversation?.id;
  const unread = conversation?.unread;

  useEffect(() => {
    if (!id || !unread) {
      return;
    }
    markRead({ workspace, mutation: nextMutation() }, id)
      .then(() => {
        queryClient.setQueryData<Conversation>(
          inboxKeys.conversation(workspace, id),
          (cached) => cached && { ...cached, unread: false },
        );
        void queryClient.invalidateQueries({ queryKey: inboxKeys.lists(workspace) });
      })
      .catch(() => undefined);
  }, [workspace, id, unread]);
}

interface Earlier {
  hasNextPage: boolean;
  isFetchingNextPage: boolean;
  fetchNextPage: () => Promise<unknown>;
}

function loadEarlier({ hasNextPage, isFetchingNextPage, fetchNextPage }: Earlier) {
  if (hasNextPage && !isFetchingNextPage) {
    void fetchNextPage();
  }
}

/*
 * isUntouched reports whether the person has not begun a reply.
 */
function isUntouched({ reply, mode, sending }: Composing): boolean {
  return reply === "" && mode === "reply" && sending === null;
}

/*
 * Suggestion is the reply Operator drafted, to take over or turn down.
 */
function Suggestion({
  workspace,
  conversation,
  suggestion,
}: {
  workspace: string;
  conversation: string;
  suggestion: ReturnType<typeof useReplyDraft>;
}) {
  const router = useRouter();
  const { draft } = suggestion;

  return (
    <DraftCard
      text={draft?.text ?? null}
      onReport={() =>
        draft && router.push({ pathname: "/report", params: { thread: draft.thread, message: draft.message } })
      }
      onUse={() => {
        write(workspace, conversation, "reply", draft?.text ?? "");
        compose(conversation, { open: true, mode: "reply" });
        suggestion.dismiss();
      }}
      end={<IconButton icon="close-line" size={18} color="text2" label="Dismiss draft" onPress={suggestion.dismiss} />}
    />
  );
}

/*
 * Newest stands under the last message: the one on its way, or the reply
 * Operator suggests.
 */
function Newest({
  workspace,
  conversation,
  writing,
  suggestion,
}: {
  workspace: string;
  conversation: string;
  writing: Composing;
  suggestion: ReturnType<typeof useReplyDraft>;
}) {
  const card = isUntouched(writing) && (suggestion.asks || suggestion.shown);

  return (
    <View style={[styles.newest, card ? styles.card : null]}>
      {writing.sending ? <OnItsWay note={writing.sending.mode === "note"} body={writing.sending.body} /> : null}
      {card && suggestion.asks ? <AIPermission /> : null}
      {card && suggestion.shown ? (
        <Suggestion workspace={workspace} conversation={conversation} suggestion={suggestion} />
      ) : null}
    </View>
  );
}

function Title({ conversation, onPress }: { conversation: Conversation; onPress: () => void }) {
  return (
    <Pressable role="button" accessibilityLabel="Details for this conversation" onPress={onPress} style={styles.title}>
      <Text weight={500} numberOfLines={1}>
        {subjectOf(conversation)}
      </Text>
      <Text size={13} color="text2" numberOfLines={1}>
        {customerName(conversation.contact)} · #{conversation.number}
      </Text>
    </Pressable>
  );
}

export default function ConversationScreen() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const router = useRouter();
  const colors = useColors();
  const { bottom } = useSafeAreaInsets();
  const { workspace: current } = useSession();
  const workspace = current ?? "";
  const { data: conversation, error } = useQuery(conversationQuery(workspace, id));
  const thread = useInfiniteQuery(messagesQuery(workspace, id));
  const messages = newestFirst(thread.data);
  const writing = useComposing(id);
  const suggestion = useReplyDraft(workspace, conversation, thread.isSuccess ? messages : []);
  useStoredDraft(workspace, id);
  useMarkRead(workspace, conversation);
  useChannel(
    `conversation:${id}`,
    (envelope) => apply(workspace, envelope),
    () => catchUp(workspace),
  );

  const customer = conversation ? customerName(conversation.contact) : "";
  const details = () => router.push({ pathname: "/details/[id]", params: { id } });
  const problem = error ?? thread.error;

  return (
    <View style={styles.fill}>
      <NavBar
        right={
          <>
            <IconButton icon="information-line" size={23} label="Conversation details" onPress={details} />
            <IconButton
              icon="sparkling-2-line"
              label="Ask Operator"
              onPress={() => router.push({ pathname: "/operator/[id]", params: { id } })}
            />
          </>
        }
      >
        {conversation ? <Title conversation={conversation} onPress={details} /> : null}
      </NavBar>
      <KeyboardAvoidingView behavior="padding" automaticOffset keyboardVerticalOffset={-bottom} style={styles.fill}>
        {problem && messages.length === 0 ? (
          <Text color="text2" style={styles.problem}>
            {messageOf(problem)}
          </Text>
        ) : (
          <FlatList
            inverted
            data={messages}
            keyExtractor={(message) => message.id}
            renderItem={({ item }) => <Entry workspace={workspace} customer={customer} message={item} />}
            ItemSeparatorComponent={Gap}
            ListHeaderComponent={
              <Newest workspace={workspace} conversation={id} writing={writing} suggestion={suggestion} />
            }
            ListFooterComponent={
              thread.isPending || thread.isFetchingNextPage ? (
                <ActivityIndicator color={colors.text3} style={styles.earlier} />
              ) : undefined
            }
            onEndReachedThreshold={0.6}
            onEndReached={() => loadEarlier(thread)}
            maintainVisibleContentPosition={{ minIndexForVisible: 0, autoscrollToTopThreshold: 40 }}
            keyboardDismissMode="interactive"
            keyboardShouldPersistTaps="handled"
            contentContainerStyle={styles.thread}
          />
        )}
        {conversation ? (
          <Composer
            workspace={workspace}
            conversation={id}
            customer={customer}
            channel={channelWord(conversation.channel)}
            bottom={bottom}
          />
        ) : null}
      </KeyboardAvoidingView>
    </View>
  );
}

function Gap() {
  return <View style={styles.gap} />;
}

const styles = StyleSheet.create({
  fill: { flex: 1 },
  title: { height: 48, justifyContent: "center", paddingHorizontal: 4 },
  problem: { flex: 1, paddingTop: 90, paddingHorizontal: 40, textAlign: "center" },
  thread: { flexGrow: 1, justifyContent: "flex-end", paddingHorizontal: 14, paddingBottom: 16 },
  newest: { gap: 16, paddingTop: 16, paddingBottom: 2 },
  card: { paddingBottom: 14 },
  earlier: { paddingVertical: 24 },
  gap: { height: 16 },
});
