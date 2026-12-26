import { useMutation, useQuery } from "@tanstack/react-query";
import { useLocalSearchParams, useRouter } from "expo-router";
import { useState } from "react";
import { StyleSheet, View } from "react-native";

import { Problem } from "@/features/auth/form-screen";
import { authConfigQuery } from "@/lib/api/auth";
import { ApiError, messageOf } from "@/lib/api/client";
import { type ReportReason, reportAnswer } from "@/lib/api/operator";
import { useSession } from "@/lib/session";
import { showToast } from "@/lib/toast";
import { LargeButton } from "@/ui/button";
import { Field } from "@/ui/field";
import { Group, Row } from "@/ui/group";
import { Icon } from "@/ui/icon";
import { Sheet } from "@/ui/sheet";
import { Text } from "@/ui/text";

const reasons: [ReportReason, string][] = [
  ["offensive", "Harmful or offensive"],
  ["wrong", "Wrong or made up"],
  ["private", "Shows private information"],
  ["other", "Something else"],
];

/*
 * ReportScreen reports one of Operator's answers. dimmi reads the reports
 * of dimmi Cloud; another server's go to whoever runs it.
 */
export default function ReportScreen() {
  const { thread, message } = useLocalSearchParams<{ thread: string; message: string }>();
  const router = useRouter();
  const { server, workspace } = useSession();
  const { data: config } = useQuery(authConfigQuery(server));
  const [reason, setReason] = useState<ReportReason | null>(null);
  const [details, setDetails] = useState("");
  const report = useMutation({
    mutationFn: (why: ReportReason) => reportAnswer(workspace ?? "", thread, message, why, details.trim()),
    onSuccess: () => {
      router.back();
      showToast("Report sent. Thank you.");
    },
  });
  const old = report.error instanceof ApiError && report.error.status === 404;
  const reader = config?.edition === "cloud" ? "dimmi" : "The people who run this server";

  return (
    <Sheet title="Report this answer" scroll>
      <View style={styles.form}>
        <Text color="text2">
          {reader} will see Operator’s answer, your name and what you write here, not the whole conversation.
        </Text>
        <Group>
          {reasons.map(([key, label]) => (
            <Row
              key={key}
              label={label}
              chevron={false}
              selected={reason === key}
              onPress={() => setReason(key)}
              end={reason === key ? <Icon name="check-line" color="accent" /> : null}
            />
          ))}
        </Group>
        <Field
          label="What’s wrong with it? (optional)"
          onChangeText={setDetails}
          multiline
          maxLength={2000}
          style={styles.details}
        />
        <LargeButton
          look="primary"
          label="Send report"
          busy={report.isPending}
          disabled={reason === null}
          onPress={() => reason && report.mutate(reason)}
        />
        <Problem>
          {old
            ? "This server can’t take reports yet. It needs an update first."
            : report.error
              ? messageOf(report.error)
              : null}
        </Problem>
      </View>
    </Sheet>
  );
}

const styles = StyleSheet.create({
  form: { gap: 16 },
  details: { height: 96, paddingTop: 12, textAlignVertical: "top" },
});
