import type { WorkspaceSummary } from "@/lib/api/auth";
import { Avatar } from "@/ui/avatar";
import { Group, Row, TwoLines } from "@/ui/group";
import { Icon } from "@/ui/icon";

const roles: Record<string, string> = { owner: "Owner", admin: "Admin", member: "Member" };

export function WorkspaceRows({
  workspaces,
  current,
  onPick,
}: {
  workspaces: WorkspaceSummary[];
  current?: string | null;
  onPick: (id: string) => void;
}) {
  return (
    <Group inset={64}>
      {workspaces.map((workspace) => (
        <Row
          key={workspace.id}
          height={64}
          chevron={current === undefined}
          selected={current === undefined ? undefined : workspace.id === current}
          accessibilityLabel={workspace.name}
          onPress={() => onPick(workspace.id)}
          end={workspace.id === current ? <Icon name="check-line" color="accent" /> : null}
        >
          <Avatar name={workspace.name} url={workspace.logo_url} />
          <TwoLines title={workspace.name} detail={roles[workspace.role] ?? workspace.role} />
        </Row>
      ))}
    </Group>
  );
}
