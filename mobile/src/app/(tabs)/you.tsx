import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useRouter } from "expo-router";
import { ScrollView, StyleSheet, View } from "react-native";

import { logOut } from "@/features/auth/log-out";
import { useAIReaders } from "@/features/operator/permission";
import { meQuery } from "@/lib/api/auth";
import { messageOf } from "@/lib/api/client";
import { type Caller, callerQuery, setAvailability, workspaceKeys } from "@/lib/api/workspace";
import { openPrivacyPolicy } from "@/lib/privacy";
import { serverName } from "@/lib/server-address";
import { allowAI, useSession } from "@/lib/session";
import { showToast } from "@/lib/toast";
import { Avatar } from "@/ui/avatar";
import { TitleBar } from "@/ui/bars";
import { Group, Row, TwoLines } from "@/ui/group";
import { Switch } from "@/ui/switch";
import { Text } from "@/ui/text";
import { chooseScheme, useColors, useScheme } from "@/ui/theme";

export default function YouScreen() {
  const router = useRouter();
  const client = useQueryClient();
  const colors = useColors();
  const scheme = useScheme();
  const { server, workspace, ai } = useSession();
  const readers = useAIReaders();
  const id = workspace ?? "";
  const { data: me } = useQuery(meQuery);
  const { data: caller } = useQuery(callerQuery(id));
  const online = caller?.availability !== "away";
  const available = useMutation({
    mutationFn: (on: boolean) => setAvailability(id, on ? "online" : "away"),
    onMutate: (on) =>
      client.setQueryData<Caller | null>(workspaceKeys.caller(id), (known) =>
        known ? { ...known, availability: on ? "online" : "away" } : known,
      ),
    onError: (error) => showToast(messageOf(error)),
    onSettled: () => client.invalidateQueries({ queryKey: workspaceKeys.caller(id) }),
  });
  const name = me?.user.name ?? "";
  const current = me?.workspaces.find((w) => w.id === workspace);

  return (
    <View style={{ flex: 1 }}>
      <TitleBar title="You" />
      <ScrollView contentContainerStyle={styles.page}>
        <Group>
          <Row height={76}>
            <View>
              <Avatar name={name || "?"} url={me?.user.avatar_url} size={48} />
              <View
                style={[styles.dot, { borderColor: colors.card, backgroundColor: online ? "#00a870" : "#8a8a8a" }]}
              />
            </View>
            <TwoLines title={name} detail={online ? "Online" : "Away"} />
          </Row>
        </Group>
        <View style={{ gap: 8 }}>
          <Group>
            <Row
              icon="phone-line"
              label="Take calls"
              end={<Switch label="Take calls" on={online} disabled={!caller} onChange={(on) => available.mutate(on)} />}
            />
          </Group>
          <Text size={13} color="text2" style={{ marginHorizontal: 16 }}>
            When this is off, you show as away and calls don’t ring you.
          </Text>
        </View>
        <View style={{ gap: 8 }}>
          <Group>
            <Row
              icon="sparkling-2-line"
              label="Let Operator use AI"
              end={<Switch label="Let Operator use AI" on={ai === true} onChange={allowAI} />}
            />
          </Group>
          <Text size={13} color="text2" style={{ marginHorizontal: 16 }}>
            Operator answers and drafts using the conversation’s messages, what you ask and what it looks up. {readers}
          </Text>
        </View>
        <Group inset={49}>
          <Row
            icon="building-line"
            label="Workspace"
            value={current?.name}
            onPress={() => router.push("/workspaces")}
          />
          <Row
            icon="moon-line"
            label="Dark mode"
            end={
              <Switch label="Dark mode" on={scheme === "dark"} onChange={(on) => chooseScheme(on ? "dark" : "light")} />
            }
          />
          <Row icon="server-line" label="Server" value={serverName(server)} />
          <Row icon="shield-keyhole-line" label="Privacy policy" onPress={openPrivacyPolicy} />
        </Group>
        <Group>
          <Row label="Log out" labelColor="red" chevron={false} onPress={() => void logOut()} />
        </Group>
      </ScrollView>
    </View>
  );
}

const styles = StyleSheet.create({
  page: { padding: 16, paddingTop: 10, gap: 20 },
  dot: { position: "absolute", right: 0, bottom: 0, width: 12, height: 12, borderRadius: 6, borderWidth: 2 },
});
