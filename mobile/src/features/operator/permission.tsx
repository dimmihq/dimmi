import { useQuery } from "@tanstack/react-query";
import { StyleSheet, View } from "react-native";

import { authConfigQuery } from "@/lib/api/auth";
import { openPrivacyPolicy } from "@/lib/privacy";
import { serverName } from "@/lib/server-address";
import { allowAI, useSession } from "@/lib/session";
import { SmallButton } from "@/ui/button";
import { Icon } from "@/ui/icon";
import { Text } from "@/ui/text";
import { useColors } from "@/ui/theme";

/*
 * useAIReaders says who gets what Operator works with. dimmi Cloud's own
 * models are named; another server, or a workspace with its own key, may
 * use any provider.
 */
export function useAIReaders(): string {
  const { server } = useSession();
  const { data } = useQuery(authConfigQuery(server));

  return data?.edition === "cloud"
    ? "They go to Anthropic or OpenAI, or to the AI provider your workspace connected. Voyage AI and Cloudflare help search and check answers."
    : `They go to the AI provider that ${serverName(server)} is set up with.`;
}

const sent = [
  "the conversation’s messages",
  "what you ask Operator",
  "what it looks up to answer, such as customer details",
];

/*
 * AIPermission asks before anything goes to an AI provider. Until the
 * person allows it, Operator neither answers nor drafts.
 */
export function AIPermission() {
  const colors = useColors();
  const { ai } = useSession();
  const readers = useAIReaders();

  return (
    <View style={[styles.card, { backgroundColor: colors.card, borderColor: colors.border }]}>
      <View style={styles.head}>
        <Icon name="sparkling-2-line" size={18} color="text2" />
        <Text role="heading" weight={600} style={styles.grow}>
          Let Operator use AI?
        </Text>
      </View>
      <Text size={15}>Operator needs AI to answer you and draft replies. For that, dimmi sends:</Text>
      <View style={styles.list}>
        {sent.map((what) => (
          <View key={what} style={styles.item}>
            <Text size={15}>•</Text>
            <Text size={15} style={styles.grow}>
              {what}
            </Text>
          </View>
        ))}
      </View>
      <Text size={15}>{readers}</Text>
      <Text size={14} color="text2">
        You can change this in the You tab.{" "}
        <Text role="link" size={14} color="accent" onPress={openPrivacyPolicy}>
          Privacy policy
        </Text>
      </Text>
      <View style={styles.foot}>
        <SmallButton look="primary" label="Allow" onPress={() => allowAI(true)} />
        {ai === null ? <SmallButton label="Not now" onPress={() => allowAI(false)} /> : null}
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  card: { borderRadius: 16, borderWidth: 1, padding: 14, gap: 10, boxShadow: "0 1px 2px rgba(0,0,0,0.05)" },
  head: { flexDirection: "row", alignItems: "center", gap: 8 },
  grow: { flex: 1 },
  list: { gap: 4 },
  item: { flexDirection: "row", gap: 8 },
  foot: { flexDirection: "row", gap: 8, marginTop: 2 },
});
