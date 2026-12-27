import { useQuery } from "@tanstack/react-query";
import { ActivityIndicator, ScrollView, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import { FormHead } from "@/features/auth/form-screen";
import { logOut } from "@/features/auth/log-out";
import { WorkspaceRows } from "@/features/workspace-rows";
import { meQuery } from "@/lib/api/auth";
import { messageOf } from "@/lib/api/client";
import { chooseWorkspace } from "@/lib/session";
import { LargeButton } from "@/ui/button";

export default function ChooseWorkspaceScreen() {
  const { top, bottom } = useSafeAreaInsets();
  const { data: me, error, refetch } = useQuery(meQuery);
  const none = me?.workspaces.length === 0;

  return (
    <ScrollView
      contentContainerStyle={{ paddingTop: top + 58, paddingBottom: bottom + 24, paddingHorizontal: 16, gap: 22 }}
    >
      <View style={{ paddingHorizontal: 8 }}>
        <FormHead
          title={none ? "No workspace yet" : "Choose a workspace"}
          detail={
            error
              ? messageOf(error)
              : none
                ? `Ask an admin of your team to invite ${me.user.email}.`
                : "You can switch any time."
          }
        />
      </View>
      {me && !none ? <WorkspaceRows workspaces={me.workspaces} onPick={(id) => chooseWorkspace(id)} /> : null}
      {!me && !error ? <ActivityIndicator /> : null}
      {none || error ? <LargeButton label="Try again" onPress={() => void refetch()} /> : null}
      {none || error ? <LargeButton label="Log out" onPress={logOut} /> : null}
    </ScrollView>
  );
}
