import { useMutation } from "@tanstack/react-query";
import { useRouter } from "expo-router";
import { useState } from "react";
import { View } from "react-native";

import { cloudServer, readServer, serverName } from "@/lib/server-address";
import { chooseServer, useSession } from "@/lib/session";
import { LargeButton } from "@/ui/button";
import { Field } from "@/ui/field";
import { Sheet } from "@/ui/sheet";
import { Text } from "@/ui/text";

/*
 * findServer checks that a dimmi server answers at the address before the
 * app moves there.
 */
async function findServer(typed: string): Promise<string> {
  const server = readServer(typed);
  if (!server) {
    throw new Error("Enter an address such as support.yourcompany.com. Outside your own network it has to use https.");
  }
  const answer = await fetch(`${server}/api/v1/auth/config`, {
    headers: { Accept: "application/json" },
    credentials: "omit",
  })
    .then((response) => (response.ok ? response.json() : null))
    .catch(() => null);
  if (!answer?.data?.edition) {
    throw new Error(`No dimmi server answers at ${serverName(server)}.`);
  }

  return server;
}

export default function ServerScreen() {
  const router = useRouter();
  const { server } = useSession();
  const [typed, setTyped] = useState(server === cloudServer ? "" : server);
  const connect = useMutation({
    mutationFn: findServer,
    onSuccess: (found) => {
      chooseServer(found);
      router.back();
    },
  });

  return (
    <Sheet title="Your own server">
      <View style={{ gap: 10 }}>
        <Field
          label="Server address"
          defaultValue={typed}
          onChangeText={setTyped}
          placeholder="support.yourcompany.com"
          keyboardType="url"
          autoCapitalize="none"
          autoCorrect={false}
          returnKeyType="go"
          onSubmitEditing={() => connect.mutate(typed)}
          error={connect.error?.message}
        />
        <Text size={14} color="text2" style={{ marginBottom: 8 }}>
          For teams that host dimmi themselves.
        </Text>
        <LargeButton
          look="primary"
          label="Connect"
          busy={connect.isPending}
          disabled={typed.trim() === ""}
          onPress={() => connect.mutate(typed)}
        />
        {server === cloudServer ? null : (
          <LargeButton
            label="Use dimmi Cloud"
            onPress={() => {
              chooseServer(cloudServer);
              router.back();
            }}
          />
        )}
      </View>
    </Sheet>
  );
}
