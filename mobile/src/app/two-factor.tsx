import { useMutation } from "@tanstack/react-query";
import { useState } from "react";

import { challenge, enter } from "@/features/auth/finish";
import { FormScreen, Problem } from "@/features/auth/form-screen";
import { signInWithSecondFactor } from "@/lib/api/auth";
import { messageOf } from "@/lib/api/client";
import { signInInBrowser } from "@/lib/browser-sign-in";
import { useStore } from "@/lib/store";
import { LargeButton } from "@/ui/button";
import { Field } from "@/ui/field";

/*
 * TwoFactorScreen takes the second step: a code from an authenticator app
 * or a recovery code. A passkey belongs to the server's own address, so
 * it is used in the browser.
 */
export default function TwoFactorScreen() {
  const methods = useStore(challenge)?.methods.map((m) => m.method) ?? ["totp"];
  const [recovering, setRecovering] = useState(!methods.includes("totp") && methods.includes("recovery_code"));
  const [code, setCode] = useState("");
  const method = recovering ? "recovery_code" : "totp";
  const finish = useMutation({ mutationFn: () => signInWithSecondFactor(method, code.trim()), onSuccess: enter });
  const browser = useMutation({ mutationFn: signInInBrowser, onSuccess: (me) => me && enter(me) });
  const failed = finish.error ?? browser.error;
  const swap = () => {
    setRecovering(!recovering);
    setCode("");
    finish.reset();
  };

  return (
    <FormScreen
      title="One more step"
      detail={recovering ? "Enter one of your recovery codes." : "Enter the code from your authenticator app."}
    >
      <Field
        key={method}
        label={recovering ? "Recovery code" : "Code"}
        onChangeText={setCode}
        autoFocus
        autoCapitalize="none"
        autoCorrect={false}
        keyboardType={recovering ? "default" : "number-pad"}
        autoComplete="one-time-code"
        textContentType={recovering ? "none" : "oneTimeCode"}
      />
      <LargeButton
        look="primary"
        label="Log in"
        busy={finish.isPending}
        disabled={code.trim().length < 6}
        onPress={() => finish.mutate()}
      />
      <Problem>{failed ? messageOf(failed) : null}</Problem>
      {methods.includes("passkey") ? (
        <LargeButton
          icon="fingerprint-line"
          label="Use a passkey in the browser"
          busy={browser.isPending}
          onPress={() => browser.mutate("/login")}
        />
      ) : null}
      {methods.includes("recovery_code") && methods.includes("totp") ? (
        <LargeButton label={recovering ? "Use the authenticator app" : "Use a recovery code"} onPress={swap} />
      ) : null}
    </FormScreen>
  );
}
