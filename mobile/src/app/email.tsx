import { useMutation, useQuery } from "@tanstack/react-query";
import { useLocalSearchParams } from "expo-router";
import { useState } from "react";
import { View } from "react-native";

import { afterFirstStep, enter } from "@/features/auth/finish";
import { FormScreen, Or, Problem } from "@/features/auth/form-screen";
import { authConfigQuery, mailSignInCode, signInWithEmailCode, signInWithPassword } from "@/lib/api/auth";
import { ApiError, messageOf } from "@/lib/api/client";
import { signInInBrowser } from "@/lib/browser-sign-in";
import { useSession } from "@/lib/session";
import { LargeButton } from "@/ui/button";
import { Field } from "@/ui/field";

/*
 * CodeForm takes the code that was mailed.
 */
function CodeForm({ email }: { email: string }) {
  const [code, setCode] = useState("");
  const withCode = useMutation({
    mutationFn: () => signInWithEmailCode(email, code.trim()),
    onSuccess: afterFirstStep,
  });
  const mail = useMutation({ mutationFn: () => mailSignInCode(email) });
  const failed = withCode.error ?? mail.error;
  const wrong = failed instanceof ApiError ? failed.fields.code : undefined;

  return (
    <FormScreen title="Check your email" detail={`We sent a sign-in code to ${email}.`}>
      <Field
        label="Code"
        value={code}
        onChangeText={setCode}
        autoFocus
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
      <LargeButton label="Send a new code" busy={mail.isPending} onPress={() => mail.mutate()} />
    </FormScreen>
  );
}

/*
 * EmailScreen finishes signing in with an address: by password, by a code
 * sent to it, or through the company's single sign-on. A server that asks
 * for a captcha before it mails anyone sends the mail from the browser.
 */
export default function EmailScreen() {
  const { email, sso, ssoName } = useLocalSearchParams<{ email: string; sso?: string; ssoName?: string }>();
  const { server } = useSession();
  const [password, setPassword] = useState("");
  const [mailed, setMailed] = useState(false);
  const { data: config } = useQuery(authConfigQuery(server));
  const captcha = Boolean(config?.captcha);
  const inBrowser = config?.capabilities?.includes("app_sign_in") ?? false;
  const canMail = Boolean(config?.magic_link && config.mail_configured && (!captcha || inBrowser));

  const withPassword = useMutation({
    mutationFn: () => signInWithPassword(email, password),
    onSuccess: afterFirstStep,
  });
  const browser = useMutation({ mutationFn: signInInBrowser, onSuccess: (me) => me && enter(me) });
  const mail = useMutation({ mutationFn: () => mailSignInCode(email), onSuccess: () => setMailed(true) });
  const failed = withPassword.error ?? browser.error ?? mail.error;
  const fields = failed instanceof ApiError ? failed.fields : {};

  if (mailed) {
    return <CodeForm email={email} />;
  }

  return (
    <FormScreen title="Welcome back" detail={email}>
      <View style={{ gap: 12 }}>
        <Field
          label="Password"
          value={password}
          onChangeText={setPassword}
          autoFocus
          secureTextEntry
          autoComplete="current-password"
          textContentType="password"
          returnKeyType="go"
          onSubmitEditing={() => password !== "" && withPassword.mutate()}
          error={fields.password}
        />
        <LargeButton
          look="primary"
          label="Log in"
          busy={withPassword.isPending}
          disabled={password === ""}
          onPress={() => withPassword.mutate()}
        />
        <Problem>{failed && !fields.password ? messageOf(failed) : null}</Problem>
      </View>
      {canMail || sso ? <Or /> : null}
      <View style={{ gap: 10 }}>
        {canMail ? (
          <LargeButton
            icon="mail-line"
            label={captcha ? "Email me a sign-in link" : "Email me a sign-in code"}
            busy={mail.isPending}
            onPress={() => (captcha ? browser.mutate("/login") : mail.mutate())}
          />
        ) : null}
        {sso ? (
          <LargeButton
            icon="key-2-line"
            label={`Continue with ${ssoName || "single sign-on"}`}
            busy={browser.isPending}
            onPress={() => browser.mutate(sso)}
          />
        ) : null}
      </View>
    </FormScreen>
  );
}
