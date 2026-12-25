import { useQuery } from "@tanstack/react-query";
import { useLocalSearchParams, useRouter } from "expo-router";
import { useState } from "react";
import { ActivityIndicator, View } from "react-native";

import { insert } from "@/features/conversation/composing";
import { savedRepliesQuery } from "@/lib/api/inbox";
import { useSession } from "@/lib/session";
import { useSettled } from "@/lib/use-settled";
import { SearchField } from "@/ui/field";
import { Group, Row, TwoLines } from "@/ui/group";
import { Sheet } from "@/ui/sheet";
import { Text } from "@/ui/text";

/*
 * SavedRepliesScreen puts one of the team's saved replies into what the
 * person is writing.
 */
export default function SavedRepliesScreen() {
  const { conversation } = useLocalSearchParams<{ conversation: string }>();
  const router = useRouter();
  const { workspace } = useSession();
  const [typed, setTyped] = useState("");
  const { data: replies, isPending } = useQuery(savedRepliesQuery(workspace ?? "", useSettled(typed.trim())));

  return (
    <Sheet title="Saved replies" scroll>
      <View style={{ gap: 12 }}>
        <SearchField label="Search saved replies" value={typed} onChange={setTyped} />
        {isPending ? <ActivityIndicator style={{ paddingVertical: 32 }} /> : null}
        {replies?.length === 0 ? (
          <Text color="text2" style={{ textAlign: "center", paddingVertical: 32 }}>
            {typed ? "No saved replies match." : "Your team has no saved replies yet."}
          </Text>
        ) : null}
        <Group>
          {(replies ?? []).map((reply) => (
            <Row
              key={reply.id}
              height={64}
              chevron={false}
              accessibilityLabel={reply.title}
              onPress={() => {
                insert(workspace ?? "", conversation, reply.body);
                router.back();
              }}
            >
              <TwoLines title={reply.title} detail={reply.body.replace(/\s+/g, " ")} />
            </Row>
          ))}
        </Group>
      </View>
    </Sheet>
  );
}
