import { useQuery } from "@tanstack/react-query";
import { useRouter } from "expo-router";

import { WorkspaceRows } from "@/features/workspace-rows";
import { meQuery } from "@/lib/api/auth";
import { chooseWorkspace, useSession } from "@/lib/session";
import { Sheet } from "@/ui/sheet";

export default function WorkspacesScreen() {
  const router = useRouter();
  const { workspace } = useSession();
  const { data: me } = useQuery(meQuery);

  return (
    <Sheet title="Workspaces" scroll>
      <WorkspaceRows
        workspaces={me?.workspaces ?? []}
        current={workspace}
        onPick={(id) => {
          router.back();
          chooseWorkspace(id);
        }}
      />
    </Sheet>
  );
}
