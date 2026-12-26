import { Image } from "expo-image";
import * as WebBrowser from "expo-web-browser";
import { memo, type ReactNode } from "react";
import { Pressable, StyleSheet, View } from "react-native";

import type { Attachment, Message } from "@/lib/api/inbox";
import { useSession } from "@/lib/session";
import { clockTime } from "@/lib/time";
import { eventLine } from "@/lib/words";
import { Avatar, pictureSource } from "@/ui/avatar";
import { Icon } from "@/ui/icon";
import { Text } from "@/ui/text";
import { useColors } from "@/ui/theme";
import { MarkdownText } from "./markdown-text";
import { sendAgain, undoSend } from "./send";

function sizeOf(bytes: number): string {
  return bytes < 1024 * 1024 ? `${Math.max(1, Math.round(bytes / 1024))} KB` : `${(bytes / 1024 / 1024).toFixed(1)} MB`;
}

function AttachmentView({ file }: { file: Attachment }) {
  const colors = useColors();
  const { server } = useSession();
  const { url } = file;
  const open = () => {
    if (url) {
      void WebBrowser.openBrowserAsync(url.startsWith("/") ? server + url : url);
    }
  };
  if (url && file.content_type.startsWith("image/")) {
    const ratio = file.width && file.height ? file.width / file.height : 4 / 3;

    return (
      <Pressable role="button" accessibilityLabel={`Open ${file.filename}`} onPress={open}>
        <Image
          source={pictureSource(server, url)}
          contentFit="cover"
          style={[styles.picture, { aspectRatio: Math.max(0.6, Math.min(2.4, ratio)), borderColor: colors.border }]}
        />
      </Pressable>
    );
  }

  return (
    <Pressable
      role="button"
      accessibilityLabel={`Open ${file.filename}`}
      disabled={!url}
      onPress={open}
      style={[styles.file, { backgroundColor: colors.card, borderColor: colors.border }]}
    >
      <Icon name="file-line" size={20} color="text2" />
      <View style={styles.shrink}>
        <Text size={14} weight={500} numberOfLines={1}>
          {file.filename}
        </Text>
        <Text size={13} color="text2">
          {file.blocked ? "Blocked by the malware scan" : url ? sizeOf(file.size_bytes) : "Checking for malware…"}
        </Text>
      </View>
    </Pressable>
  );
}

/*
 * Frame lays out one entry: the bubble on its side, and who and when
 * under it.
 */
function Frame({
  theirs,
  note,
  children,
  under,
}: {
  theirs: boolean;
  note?: boolean;
  children: ReactNode;
  under: ReactNode;
}) {
  const colors = useColors();

  return (
    <View style={{ alignItems: theirs ? "flex-start" : "flex-end" }}>
      <View
        style={[
          styles.bubble,
          theirs
            ? { backgroundColor: colors.fill, borderColor: "transparent" }
            : {
                backgroundColor: colors.card,
                borderColor: note ? colors.noteLine : "transparent",
                boxShadow: "0 1px 1px rgba(0,0,0,0.05)",
              },
        ]}
      >
        {children}
      </View>
      {under}
    </View>
  );
}

function Said({ workspace, customer, message }: { workspace: string; customer: string; message: Message }) {
  const note = message.type === "note";
  const theirs = message.author.type === "contact";
  const files = message.attachments ?? [];
  const waits = Boolean(message.scheduled_send_at) && Date.parse(message.scheduled_send_at ?? "") > Date.now() - 2000;

  return (
    <Frame
      theirs={theirs}
      note={note}
      under={
        <>
          <View style={styles.under}>
            {note ? (
              <Icon name="lock-2-line" size={16} color="text3" />
            ) : (
              <Avatar name={message.author.name} url={message.author.avatar_url} size={18} />
            )}
            <Text size={13} weight={500} color="text2" numberOfLines={1} style={styles.shrink}>
              {message.author.name}
            </Text>
            <Text size={13} color="text3">
              {clockTime(message.created_at)}
            </Text>
          </View>
          {note ? (
            <Text size={13} color="text3" style={styles.aside}>
              Not visible to {customer}
            </Text>
          ) : null}
          {waits ? (
            <Action words="Sends in a few seconds." label="Undo" onPress={() => void undoSend(workspace, message)} />
          ) : null}
          {message.delivery_status === "failed" ? (
            <Action
              red
              words={message.delivery_error || "Not delivered."}
              label="Try again"
              onPress={() => void sendAgain(workspace, message)}
            />
          ) : null}
        </>
      }
    >
      {message.body ? (
        message.body_format === "plain" ? (
          <Text selectable>{message.body}</Text>
        ) : (
          <MarkdownText source={message.body} />
        )
      ) : null}
      {files.map((file) => (
        <AttachmentView key={file.id} file={file} />
      ))}
    </Frame>
  );
}

function Action({ words, label, red, onPress }: { words: string; label: string; red?: boolean; onPress: () => void }) {
  return (
    <View style={[styles.under, styles.action]}>
      <Text size={13} color={red ? "red" : "text3"} style={styles.shrink}>
        {words}
      </Text>
      <Pressable role="button" onPress={onPress} hitSlop={12}>
        <Text size={13} weight={500} color="accent">
          {label}
        </Text>
      </Pressable>
    </View>
  );
}

/*
 * Entry is one line of a thread: something somebody said, or something
 * that happened.
 */
export const Entry = memo(function Entry(props: { workspace: string; customer: string; message: Message }) {
  const { fill } = useColors();
  const line = eventLine(props.message);
  if (line === null) {
    return <Said {...props} />;
  }

  return (
    <View style={[styles.event, { backgroundColor: fill }]}>
      <Text size={13} weight={500} color="text2" style={styles.center}>
        {line}
      </Text>
    </View>
  );
});

/*
 * OnItsWay is what the person just sent, until the server has it.
 */
export function OnItsWay({ note, body }: { note: boolean; body: string }) {
  return (
    <View style={styles.faded}>
      <Frame
        theirs={false}
        note={note}
        under={
          <Text size={13} color="text3" style={styles.aside}>
            {note ? "Saving…" : "Sending…"}
          </Text>
        }
      >
        <MarkdownText source={body} />
      </Frame>
    </View>
  );
}

const styles = StyleSheet.create({
  bubble: { maxWidth: 316, borderRadius: 20, borderWidth: 1, paddingVertical: 10, paddingHorizontal: 12, gap: 8 },
  under: { marginTop: 5, paddingHorizontal: 4, flexDirection: "row", alignItems: "center", gap: 6, maxWidth: 316 },
  action: { marginTop: 2 },
  aside: { paddingHorizontal: 4, paddingTop: 1 },
  shrink: { flexShrink: 1, minWidth: 0 },
  picture: { width: 240, maxWidth: "100%", borderRadius: 10, borderWidth: StyleSheet.hairlineWidth },
  file: { flexDirection: "row", alignItems: "center", gap: 10, borderWidth: 1, borderRadius: 10, padding: 10 },
  event: { alignSelf: "center", borderRadius: 14, paddingVertical: 4, paddingHorizontal: 9, maxWidth: "92%" },
  center: { textAlign: "center" },
  faded: { opacity: 0.6 },
});
