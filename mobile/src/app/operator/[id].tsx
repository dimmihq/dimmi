import { useQuery } from "@tanstack/react-query";
import { useLocalSearchParams, useRouter } from "expo-router";
import { useRef } from "react";
import { ScrollView, type ScrollViewInstance, StyleSheet, View } from "react-native";
import { KeyboardAvoidingView } from "react-native-keyboard-controller";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import { compose, write } from "@/features/conversation/composing";
import { AskBar, Turns } from "@/features/operator/chat";
import { AIPermission } from "@/features/operator/permission";
import { useOperator } from "@/features/operator/use-operator";
import { conversationQuery } from "@/lib/api/inbox";
import { useSession } from "@/lib/session";
import { subjectOf } from "@/lib/words";
import { IconButton, SmallButton } from "@/ui/button";
import { Group, Row } from "@/ui/group";
import { Icon } from "@/ui/icon";
import { Sheet } from "@/ui/sheet";
import { Text } from "@/ui/text";

/*
 * OperatorSheet talks to Operator over the conversation it is about.
 */
export default function OperatorSheet() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const router = useRouter();
  const { bottom } = useSafeAreaInsets();
  const { workspace: current } = useSession();
  const workspace = current ?? "";
  const { data: conversation } = useQuery(conversationQuery(workspace, id));
  const operator = useOperator(workspace, id);
  const scroll = useRef<ScrollViewInstance>(null);
  const started = (operator.thread?.messages.length ?? 0) > 0 || operator.live !== null;
  const asked = new Set(operator.thread?.messages.map((message) => message.body));
  const starters = [
    { icon: "file-list-3-line", label: "Brief me", onPress: operator.brief },
    { icon: "quill-pen-line", label: "Draft a reply", onPress: () => operator.ask("Draft a reply") },
    {
      icon: "price-tag-3-line",
      label: "Suggest tags and an owner",
      onPress: () => operator.ask("Suggest tags and an owner"),
    },
  ] as const;
  const takeDraft = (draft: string) => {
    compose(id, { open: true, mode: "reply" });
    write(workspace, id, "reply", draft);
    router.back();
  };

  return (
    <Sheet
      fill
      title="Operator"
      mark={<Icon name="sparkling-2-line" size={20} color="text2" />}
      right={
        started ? (
          <IconButton icon="edit-box-line" size={21} label="New chat" onPress={() => void operator.fresh()} />
        ) : null
      }
    >
      <KeyboardAvoidingView behavior="padding" automaticOffset keyboardVerticalOffset={-bottom} style={styles.fill}>
        <ScrollView
          ref={scroll}
          style={styles.fill}
          contentContainerStyle={styles.page}
          keyboardDismissMode="interactive"
          keyboardShouldPersistTaps="handled"
          onContentSizeChange={() => started && scroll.current?.scrollToEnd({ animated: true })}
        >
          {operator.allowed ? null : <AIPermission />}
          {started || !operator.allowed ? null : (
            <View style={styles.start}>
              <Text color="text2" style={styles.about}>
                About “{conversation ? subjectOf(conversation) : "this conversation"}”. Customers never see this chat.
              </Text>
              <Group inset={48}>
                {starters.map((starter) => (
                  <Row key={starter.label} height={48} {...starter} />
                ))}
              </Group>
            </View>
          )}
          <Turns operator={operator} onUseDraft={takeDraft} />
          {started && !operator.live ? (
            <View style={styles.next}>
              {starters
                .filter((starter) => !asked.has(starter.label))
                .map((starter) => (
                  <SmallButton key={starter.label} {...starter} />
                ))}
            </View>
          ) : null}
        </ScrollView>
        {operator.allowed ? <AskBar operator={operator} bottom={bottom} /> : null}
      </KeyboardAvoidingView>
    </Sheet>
  );
}

const styles = StyleSheet.create({
  fill: { flex: 1 },
  page: { padding: 16, paddingTop: 6, gap: 18 },
  start: { gap: 16 },
  next: { flexDirection: "row", flexWrap: "wrap", gap: 8 },
  about: { marginHorizontal: 4 },
});
