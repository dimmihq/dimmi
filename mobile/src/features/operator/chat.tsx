import { useRouter } from "expo-router";
import { useState } from "react";
import { ActivityIndicator, Pressable, StyleSheet, TextInput, View } from "react-native";

import { MarkdownText } from "@/features/conversation/markdown-text";
import type { OperatorMessage, OperatorStep } from "@/lib/api/operator";
import { useDictation } from "@/lib/dictation";
import { IconButton, SendButton } from "@/ui/button";
import { Icon } from "@/ui/icon";
import { Listening } from "@/ui/listening";
import { font, Text } from "@/ui/text";
import { useColors, useScheme } from "@/ui/theme";
import { ChangesetCard } from "./changeset-card";
import { DraftCard } from "./draft-card";
import type { Operator } from "./use-operator";

function Asked({ text }: { text: string }) {
  const { card } = useColors();

  return (
    <View style={[styles.asked, { backgroundColor: card }]}>
      <Text>{text}</Text>
    </View>
  );
}

function Drafts({ steps, onUse }: { steps: OperatorStep[]; onUse?: (draft: string) => void }) {
  return steps
    .flatMap((step) => (step.draft ? [step.draft] : []))
    .map((draft) => (onUse ? <DraftCard key={draft} text={draft} onUse={() => onUse(draft)} /> : null));
}

/*
 * Report lets the person tell whoever runs the server that an answer
 * should not have been written.
 */
function Report({ thread, message }: { thread: string; message: string }) {
  const router = useRouter();

  return (
    <Pressable
      role="button"
      accessibilityLabel="Report this answer"
      hitSlop={{ top: 8, bottom: 14, right: 16 }}
      onPress={() => router.push({ pathname: "/report", params: { thread, message } })}
      style={styles.report}
    >
      <Icon name="flag-line" size={14} color="text3" />
      <Text size={13} color="text3">
        Report
      </Text>
    </Pressable>
  );
}

/*
 * Turns are the questions and answers so far, each answer with the reply
 * it drafted and the changes it proposed, and the one under way.
 */
export function Turns({ operator, onUseDraft }: { operator: Operator; onUseDraft?: (draft: string) => void }) {
  const { thread, live, failure } = operator;
  const working = live?.steps.at(-1)?.summary ?? "Thinking…";
  const turn = (message: OperatorMessage) =>
    message.role === "user" ? (
      <Asked key={message.id} text={message.body} />
    ) : (
      <View key={message.id} style={styles.answer}>
        {message.body ? <MarkdownText source={message.body} /> : null}
        {message.status === "failed" && !message.body ? (
          <Text color="text2">Operator could not answer this one.</Text>
        ) : null}
        <Drafts steps={message.steps} onUse={onUseDraft} />
        {thread?.changesets
          .filter((changeset) => changeset.message_id === message.id)
          .map((changeset) => (
            <ChangesetCard key={changeset.id} changeset={changeset} onDecide={operator.decide} />
          ))}
        {thread && message.status !== "failed" ? <Report thread={thread.id} message={message.id} /> : null}
      </View>
    );

  return (
    <View style={styles.turns}>
      {thread?.messages.map(turn)}
      {live?.question && thread?.messages.at(-1)?.body !== live.question ? <Asked text={live.question} /> : null}
      {live ? (
        <View style={styles.answer}>
          {live.text ? <MarkdownText source={live.text} /> : null}
          <View style={styles.working}>
            <ActivityIndicator size="small" />
            <Text role="status" size={14} color="text2" numberOfLines={1} style={styles.grow}>
              {working}
            </Text>
          </View>
        </View>
      ) : null}
      {failure ? (
        <Text role="alert" size={15} color="red">
          {failure}
        </Text>
      ) : null}
    </View>
  );
}

/*
 * AskBar takes a question for Operator, typed or spoken.
 */
export function AskBar({ operator, bottom }: { operator: Operator; bottom: number }) {
  const colors = useColors();
  const scheme = useScheme();
  const [question, setQuestion] = useState("");
  const dictation = useDictation(question, setQuestion);
  const send = () => {
    dictation.stop();
    if (question.trim() !== "" && operator.ready && !operator.live) {
      operator.ask(question.trim());
      setQuestion("");
    }
  };

  return (
    <View
      style={{
        backgroundColor: colors.card,
        borderTopColor: colors.line,
        borderTopWidth: StyleSheet.hairlineWidth,
        paddingBottom: bottom,
      }}
    >
      <View style={styles.bar}>
        <TextInput
          accessibilityLabel="Ask Operator"
          placeholder="Ask Operator…"
          placeholderTextColor={colors.text2}
          selectionColor={colors.accent}
          keyboardAppearance={scheme}
          maxFontSizeMultiplier={1.4}
          value={question}
          onChangeText={(text) => {
            dictation.stop();
            setQuestion(text);
          }}
          multiline
          style={[font(16), styles.input, { color: colors.text }]}
        />
        {dictation.listening ? (
          <Listening onStop={dictation.stop} words={false} />
        ) : (
          <IconButton icon="mic-line" label="Dictate" onPress={dictation.start} />
        )}
        {operator.live ? (
          <IconButton icon="stop-fill" label="Stop Operator" onPress={operator.stop} />
        ) : question.trim() !== "" ? (
          <SendButton onPress={send} disabled={!operator.ready} />
        ) : null}
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  turns: { gap: 18 },
  asked: {
    alignSelf: "flex-end",
    maxWidth: 300,
    borderRadius: 16,
    paddingVertical: 11,
    paddingHorizontal: 13,
    boxShadow: "0 1px 1px rgba(0,0,0,0.05)",
  },
  answer: { gap: 14 },
  report: { flexDirection: "row", alignItems: "center", alignSelf: "flex-start", gap: 4 },
  working: { flexDirection: "row", alignItems: "center", gap: 8 },
  grow: { flex: 1 },
  bar: { minHeight: 54, flexDirection: "row", alignItems: "center", gap: 6, paddingLeft: 16, paddingRight: 10 },
  input: { flex: 1, maxHeight: 120, paddingTop: 16, paddingBottom: 16, outlineWidth: 0 },
});
