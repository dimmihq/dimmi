import { useRouter } from "expo-router";
import { useEffect, useRef } from "react";
import { ActivityIndicator, Keyboard, Pressable, ScrollView, StyleSheet, TextInput, View } from "react-native";

import { sendTyping } from "@/lib/api/inbox";
import { useDictation } from "@/lib/dictation";
import { openPicker } from "@/lib/picker";
import { IconButton, SendButton } from "@/ui/button";
import { Icon } from "@/ui/icon";
import { Listening } from "@/ui/listening";
import { font, Text } from "@/ui/text";
import { useColors, useScheme } from "@/ui/theme";
import { attachFiles, attachPhotos, removeFile } from "./attach";
import { type Composing, compose, type Mode, useComposing, write } from "./composing";
import { canSend, sendComposed } from "./send";

/* How long a sheet takes to leave, before the phone can show its own picker. */
const sheetLeaves = 500;
const typingEvery = 4000;

/*
 * useTypingReport tells teammates in the conversation that the person is
 * writing a reply, at most every few seconds. Notes are not reported.
 */
function useTypingReport(workspace: string, conversation: string) {
  const last = useRef(0);

  return () => {
    if (Date.now() - last.current > typingEvery) {
      last.current = Date.now();
      sendTyping(workspace, conversation, "start").catch(() => undefined);
    }
  };
}

function ModeTab({ label, on, onPress }: { label: string; on: boolean; onPress: () => void }) {
  const { selected } = useColors();

  return (
    <Pressable
      role="tab"
      accessibilityState={{ selected: on }}
      hitSlop={6}
      onPress={onPress}
      style={[styles.mode, on && { backgroundColor: selected }]}
    >
      <Text size={14} weight={500} color={on ? "text" : "text2"}>
        {label}
      </Text>
    </Pressable>
  );
}

function Files({ conversation, files }: { conversation: string; files: Composing["files"] }) {
  const { fill } = useColors();
  if (files.length === 0) {
    return null;
  }

  return (
    <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={styles.files}>
      {files.map((file) => (
        <View key={file.key} style={[styles.file, { backgroundColor: fill }]}>
          {file.attachment ? <Icon name="file-line" size={16} color="text2" /> : <ActivityIndicator size="small" />}
          <Text size={14} weight={500} numberOfLines={1} style={styles.fileName}>
            {file.name}
          </Text>
          <Pressable
            role="button"
            accessibilityLabel={`Remove ${file.name}`}
            hitSlop={12}
            onPress={() => removeFile(conversation, file.key)}
          >
            <Icon name="close-line" size={16} color="text2" />
          </Pressable>
        </View>
      ))}
    </ScrollView>
  );
}

interface Props {
  workspace: string;
  conversation: string;
  customer: string;
  channel: string;
  bottom: number;
}

/*
 * Composer rests as one line and opens to write in: a reply to the
 * customer or a note to the team, typed or spoken.
 */
export function Composer({ workspace, conversation, customer, channel, bottom }: Props) {
  const router = useRouter();
  const colors = useColors();
  const scheme = useScheme();
  const now = useComposing(conversation);
  const { open, mode } = now;
  const text = now[mode];
  const note = mode === "note";
  const report = useTypingReport(workspace, conversation);
  const change = (next: string) => write(workspace, conversation, mode, next);
  const dictation = useDictation(text, change);
  const placeholder = note ? "Write a note only your team sees…" : `Reply to ${customer}…`;
  const start = (next: Mode) => {
    dictation.stop();
    compose(conversation, { open: true, mode: next });
  };
  const speak = () => {
    compose(conversation, { open: true });
    dictation.start();
  };
  const attach = () =>
    openPicker({
      title: "Attach",
      choices: [
        { key: "photos", label: "Photos and videos", mark: <Icon name="image-line" size={21} color="text2" /> },
        { key: "files", label: "Files", mark: <Icon name="file-line" size={21} color="text2" /> },
      ],
      onPick: (key) =>
        setTimeout(() => void (key === "photos" ? attachPhotos : attachFiles)(workspace, conversation), sheetLeaves),
    });

  useEffect(() => {
    if (!open) {
      Keyboard.dismiss();
    }
  }, [open]);

  const frame = [styles.composer, { backgroundColor: colors.card, borderTopColor: colors.line, paddingBottom: bottom }];
  if (!open) {
    const waiting = now.reply.trim();

    return (
      <View style={frame}>
        <View style={styles.rest}>
          <Pressable
            role="button"
            accessibilityLabel={waiting ? "Go on with your reply" : `Reply to ${customer}`}
            onPress={() => start("reply")}
            style={styles.restField}
          >
            <Icon name="chat-quote-line" size={20} color="text2" />
            <Text color={waiting ? "text" : "text2"} numberOfLines={1} style={styles.grow}>
              {waiting || `Reply to ${customer}…`}
            </Text>
          </Pressable>
          <IconButton icon="mic-line" label="Dictate a reply" onPress={speak} />
          <Pressable role="button" accessibilityLabel="Write a note" onPress={() => start("note")} style={styles.note}>
            <Icon name="sticky-note-line" size={19} color="text2" />
            <Text size={15} weight={500} color="text2">
              Note
            </Text>
          </Pressable>
        </View>
      </View>
    );
  }

  return (
    <View style={frame}>
      <View style={styles.head} role="tablist">
        <ModeTab label="Reply" on={!note} onPress={() => start("reply")} />
        <ModeTab label="Note" on={note} onPress={() => start("note")} />
        <Text size={13} color="text2" numberOfLines={1} style={styles.aside}>
          {note ? "Only your team sees this" : `To ${customer} · ${channel}`}
        </Text>
        <IconButton
          icon="arrow-down-s-line"
          label="Close the composer"
          onPress={() => {
            dictation.stop();
            compose(conversation, { open: false });
          }}
        />
      </View>
      <TextInput
        accessibilityLabel={placeholder}
        placeholder={placeholder}
        placeholderTextColor={colors.text2}
        selectionColor={colors.accent}
        keyboardAppearance={scheme}
        maxFontSizeMultiplier={1.4}
        value={text}
        onChangeText={(next) => {
          dictation.stop();
          change(next);
          if (!note && next.trim() !== "") {
            report();
          }
        }}
        autoFocus={!dictation.listening}
        multiline
        style={[font(16), styles.input, { color: colors.text }]}
      />
      {note ? null : <Files conversation={conversation} files={now.files} />}
      <View style={styles.tools}>
        {dictation.listening ? (
          <Listening onStop={dictation.stop} />
        ) : (
          <>
            {note ? null : <IconButton icon="attachment-2" size={21} label="Attach a file" onPress={attach} />}
            <IconButton
              icon="chat-quote-line"
              size={21}
              label="Saved replies"
              onPress={() => router.push({ pathname: "/saved-replies", params: { conversation } })}
            />
            <IconButton
              icon="sparkling-2-line"
              size={21}
              label="Ask Operator"
              onPress={() => router.push({ pathname: "/operator/[id]", params: { id: conversation } })}
            />
            <View style={styles.grow} />
            <IconButton icon="mic-line" label="Dictate" onPress={dictation.start} />
            <View style={styles.send}>
              <SendButton
                disabled={!canSend(now)}
                busy={now.sending !== null}
                onPress={() => void sendComposed(workspace, conversation)}
              />
            </View>
          </>
        )}
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  composer: { borderTopWidth: StyleSheet.hairlineWidth, paddingHorizontal: 8 },
  rest: { height: 54, flexDirection: "row", alignItems: "center" },
  restField: {
    flex: 1,
    minWidth: 0,
    height: 54,
    flexDirection: "row",
    alignItems: "center",
    gap: 10,
    paddingHorizontal: 8,
  },
  note: { height: 44, flexDirection: "row", alignItems: "center", gap: 7, paddingHorizontal: 10 },
  grow: { flex: 1, minWidth: 0 },
  head: { height: 48, flexDirection: "row", alignItems: "center", gap: 2, paddingLeft: 2 },
  mode: { height: 32, borderRadius: 8, paddingHorizontal: 10, justifyContent: "center" },
  aside: { flex: 1, textAlign: "right" },
  input: {
    minHeight: 60,
    maxHeight: 168,
    paddingTop: 4,
    paddingBottom: 8,
    paddingHorizontal: 8,
    textAlignVertical: "top",
    outlineWidth: 0,
  },
  files: { gap: 8, paddingHorizontal: 8, paddingBottom: 8 },
  file: {
    height: 36,
    maxWidth: 220,
    borderRadius: 8,
    paddingHorizontal: 10,
    flexDirection: "row",
    alignItems: "center",
    gap: 6,
  },
  fileName: { flexShrink: 1 },
  tools: { minHeight: 48, flexDirection: "row", alignItems: "center", paddingBottom: 4 },
  send: { paddingLeft: 6, paddingRight: 6 },
});
