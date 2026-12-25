import { useMutation, useQuery } from "@tanstack/react-query";
import { useLocalSearchParams } from "expo-router";
import { useState } from "react";

import { afterFirstStep } from "@/features/auth/finish";
import { FormScreen, Problem } from "@/features/auth/form-screen";
import { authConfigQuery, mailSignInCode, needsWebsite, signInWithEmailCode } from "@/lib/api/auth";
import { ApiError, messageOf } from "@/lib/api/client";
import { serverName } from "@/lib/server-address";
import { useSession } from "@/lib/session";
import { showToast } from "@/lib/toast";
import { LargeButton } from "@/ui/button";
import { Field } from "@/ui/field";

/*
 * EmailScreen takes the code that was mailed.
 */
export default function EmailScreen() {
  const { email } = useLocalSearchParams<{ email: string }>();
  const { server } = useSession();
  const [code, setCode] = useState("");
  const { data: config } = useQuery(authConfigQuery(server));
  const website = config !== undefined && needsWebsite(config);
  const withCode = useMutation({
    mutationFn: () => signInWithEmailCode(email, code.trim()),
    onSuccess: afterFirstStep,
  });
  const mail = useMutation({
    mutationFn: async () => config && mailSignInCode(config, email),
    onSuccess: () => showToast("We sent a new code."),
  });
  const failed = withCode.error ?? mail.error;
  const wrong = failed instanceof ApiError ? failed.fields.code : undefined;
  const detail = website
    ? `Open ${serverName(server)}/login in a browser and ask for a sign-in email to ${email}. Enter the code from it here.`
    : `If ${email} has an account, we sent it a sign-in code.`;

  return (
    <FormScreen title="Check your email" detail={detail}>
      <Field
        label="Code"
        value={code}
        onChangeText={setCode}
        autoFocus
        autoCapitalize="none"
        autoCorrect={false}
        keyboardType="number-pad"
        autoComplete="one-time-code"
        textContentType="oneTimeCode"
        error={wrong}
      />
      <LargeButton
        look="primary"
        label="Log in"
        busy={withCode.isPending}
        disabled={code.trim().length < 4}
        onPress={() => withCode.mutate()}
      />
      <Problem>{failed && !wrong ? messageOf(failed) : null}</Problem>
      {website ? null : <LargeButton label="Send a new code" busy={mail.isPending} onPress={() => mail.mutate()} />}
    </FormScreen>
  );
}
