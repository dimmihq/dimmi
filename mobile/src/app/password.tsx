import { useMutation } from "@tanstack/react-query";
import { useLocalSearchParams } from "expo-router";
import { type ComponentRef, useRef, useState } from "react";
import type { TextInput } from "react-native";

import { unlessCompany } from "@/features/auth/company";
import { afterFirstStep } from "@/features/auth/finish";
import { FormScreen, Problem } from "@/features/auth/form-screen";
import { signInWithPassword } from "@/lib/api/auth";
import { messageOf } from "@/lib/api/client";
import { useSession } from "@/lib/session";
import { LargeButton } from "@/ui/button";
import { Field } from "@/ui/field";

/*
 * PasswordScreen is the way in for someone who can't open their email,
 * such as a store's reviewer. Both fields are here so that a password
 * manager can fill them together.
 */
export default function PasswordScreen() {
  const { email: typed = "" } = useLocalSearchParams<{ email?: string }>();
  const { server } = useSession();
  const [email, setEmail] = useState(typed);
  const [password, setPassword] = useState("");
  const secret = useRef<ComponentRef<typeof TextInput>>(null);
  const address = email.trim();
  const complete = address.includes("@") && password !== "";
  const logIn = useMutation({
    mutationFn: () =>
      unlessCompany(server, address, async () => afterFirstStep(await signInWithPassword(address, password))),
  });

  return (
    <FormScreen title="Use a password" detail="Log in with your dimmi email and password.">
      <Field
        label="Work email"
        defaultValue={typed}
        onChangeText={setEmail}
        placeholder="you@company.com"
        autoFocus={typed === ""}
        keyboardType="email-address"
        autoCapitalize="none"
        autoCorrect={false}
        autoComplete="email"
        textContentType="username"
        returnKeyType="next"
        submitBehavior="submit"
        onSubmitEditing={() => secret.current?.focus()}
      />
      <Field
        ref={secret}
        label="Password"
        onChangeText={setPassword}
        autoFocus={typed !== ""}
        secureTextEntry
        autoCapitalize="none"
        autoCorrect={false}
        autoComplete="current-password"
        textContentType="password"
        returnKeyType="go"
        onSubmitEditing={() => complete && logIn.mutate()}
      />
      <LargeButton
        look="primary"
        label="Log in"
        busy={logIn.isPending}
        disabled={!complete}
        onPress={() => logIn.mutate()}
      />
      <Problem>{logIn.error ? messageOf(logIn.error) : null}</Problem>
    </FormScreen>
  );
}
