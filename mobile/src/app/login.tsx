import { useMutation, useQuery } from "@tanstack/react-query";
import { useRouter } from "expo-router";
import { useState } from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { KeyboardAwareScrollView } from "react-native-keyboard-controller";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import { unlessCompany } from "@/features/auth/company";
import { FormHead, Problem } from "@/features/auth/form-screen";
import { authConfigQuery, mailSignInCode } from "@/lib/api/auth";
import { messageOf } from "@/lib/api/client";
import { openPrivacyPolicy } from "@/lib/privacy";
import { serverName } from "@/lib/server-address";
import { useSession } from "@/lib/session";
import { LargeButton } from "@/ui/button";
import { Field } from "@/ui/field";
import { Logo } from "@/ui/logo";
import { Text } from "@/ui/text";

/*
 * LoginScreen takes a work address and mails it a code, or goes on to ask
 * for a password. The server's name at the foot is how a team that hosts
 * dimmi itself points the app at its own.
 */
export default function LoginScreen() {
  const router = useRouter();
  const { top, bottom } = useSafeAreaInsets();
  const { server } = useSession();
  const [email, setEmail] = useState("");
  const config = useQuery(authConfigQuery(server));

  const next = useMutation({
    mutationFn: (address: string) =>
      unlessCompany(server, address, async (auth) => {
        await mailSignInCode(auth, address);
        router.push({ pathname: "/email", params: { email: address } });
      }),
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
        {config.data?.password_login === false ? null : (
          <Pressable
            role="button"
            onPress={() => router.push({ pathname: "/password", params: { email: address } })}
            style={[styles.quiet, { alignSelf: "center" }]}
          >
            <Text size={14} color="text2">
              Use a password
            </Text>
          </Pressable>
        )}
      </View>
      <View style={{ flex: 1 }} />
      <View style={styles.foot}>
        <Pressable
          role="button"
          accessibilityLabel="Change server"
          onPress={() => router.push("/server")}
          style={styles.quiet}
        >
          <Text size={14} color="text3">
            {serverName(server)}
          </Text>
        </Pressable>
        <Text size={14} color="text3">
          ·
        </Text>
        <Pressable role="link" onPress={openPrivacyPolicy} style={styles.quiet}>
          <Text size={14} color="text3">
            Privacy policy
          </Text>
        </Pressable>
      </View>
    </KeyboardAwareScrollView>
  );
}

const styles = StyleSheet.create({
  page: { flexGrow: 1, paddingHorizontal: 24 },
  head: { marginTop: 24, marginBottom: 28 },
  form: { gap: 12 },
  quiet: { height: 44, justifyContent: "center", paddingHorizontal: 12 },
  foot: { flexDirection: "row", alignItems: "center", justifyContent: "center", marginTop: 24 },
});
