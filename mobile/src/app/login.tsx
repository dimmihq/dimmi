import { useMutation, useQuery } from "@tanstack/react-query";
import { useRouter } from "expo-router";
import { useState } from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { KeyboardAwareScrollView } from "react-native-keyboard-controller";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import { enter } from "@/features/auth/finish";
import { FormHead, Problem } from "@/features/auth/form-screen";
import { authConfigQuery, knowsApp, lookupSSO, mailSignInCode } from "@/lib/api/auth";
import { messageOf } from "@/lib/api/client";
import { signInInBrowser } from "@/lib/browser-sign-in";
import { queryClient } from "@/lib/query";
import { serverName } from "@/lib/server-address";
import { useSession } from "@/lib/session";
import { LargeButton } from "@/ui/button";
import { Field } from "@/ui/field";
import { Logo } from "@/ui/logo";
import { Text } from "@/ui/text";

/*
 * LoginScreen takes a work address and mails it a code. An address whose
 * company requires single sign-on goes there instead, since the server
 * accepts nothing else from it. The server's name at the foot is how a
 * team that hosts dimmi itself points the app at its own.
 */
export default function LoginScreen() {
  const router = useRouter();
  const { top, bottom } = useSafeAreaInsets();
  const { server } = useSession();
  const [email, setEmail] = useState("");
  const config = useQuery(authConfigQuery(server));

  const next = useMutation({
    mutationFn: async (address: string) => {
      const auth = config.data ?? (await queryClient.fetchQuery(authConfigQuery(server)));
      const sso = auth.sso_available && knowsApp(auth) ? await lookupSSO(address) : null;
      if (sso?.enforced && sso.redirect_url) {
        const me = await signInInBrowser(sso.redirect_url);
        if (me) {
          enter(me);
        }
        return;
      }
      await mailSignInCode(auth, address);
      router.push({ pathname: "/email", params: { email: address } });
    },
  });
  const address = email.trim();
  const problem = next.error ?? config.error;

  return (
    <KeyboardAwareScrollView
      keyboardShouldPersistTaps="handled"
      bottomOffset={24}
      contentContainerStyle={[styles.page, { paddingTop: top + 74, paddingBottom: bottom + 8 }]}
    >
      <Logo />
      <View style={styles.head}>
        <FormHead title="Log in to dimmi" detail="Answer customers from your phone." />
      </View>
      <View style={styles.form}>
        <Field
          label="Work email"
          value={email}
          onChangeText={setEmail}
          placeholder="you@company.com"
          keyboardType="email-address"
          autoCapitalize="none"
          autoCorrect={false}
          autoComplete="email"
          textContentType="username"
          returnKeyType="send"
          onSubmitEditing={() => address.includes("@") && next.mutate(address)}
        />
        <LargeButton
          look="primary"
          label="Continue"
          busy={next.isPending}
          disabled={!address.includes("@")}
          onPress={() => next.mutate(address)}
        />
        <Problem>{problem ? messageOf(problem) : null}</Problem>
      </View>
      <View style={{ flex: 1 }} />
      <Pressable
        role="button"
        accessibilityLabel="Change server"
        onPress={() => router.push("/server")}
        style={styles.server}
      >
        <Text size={14} color="text3">
          {serverName(server)}
        </Text>
      </Pressable>
    </KeyboardAwareScrollView>
  );
}

const styles = StyleSheet.create({
  page: { flexGrow: 1, paddingHorizontal: 24 },
  head: { marginTop: 24, marginBottom: 28 },
  form: { gap: 12 },
  server: { height: 44, marginTop: 24, alignItems: "center", justifyContent: "center" },
});
