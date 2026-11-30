import { createFileRoute, redirect } from "@tanstack/react-router";

import { AccessRequired } from "@/features/auth/access-required";
import { PageOutlet } from "@/features/layout/page-outlet";
import { AppShell } from "@/features/shell/app-shell";
import { NotAMember } from "@/features/shell/not-a-member";
import { PageGuard } from "@/features/shell/page-guard";
import { addressed, showSlug } from "@/features/shell/workspace";
import { workspaceQuery } from "@/lib/api/workspace";
import { currentUser } from "@/lib/session";
import { recordSession } from "@/lib/sessions";

export const Route = createFileRoute("/d")({
  beforeLoad: async ({ context, location }) => {
    const me = await currentUser(context.queryClient);
    if (!me) {
      throw redirect({ to: "/login", search: { redirect: location.href } });
    }
    const { workspace: current, missing, stale } = addressed(me.workspaces);
    if (current) {
      recordSession({ id: me.user.id, workspace: current });
    }
    if (missing) {
      return { missing };
    }
    if (!current) {
      throw redirect({ to: (me.awaiting_access ?? []).length > 0 ? "/waiting" : "/onboarding" });
    }
    if (stale) {
      showSlug(current.slug);
    }
    const workspace = await context.queryClient
      .query({ ...workspaceQuery(current.id), staleTime: 60_000 })
      .catch(() => null);
    if (workspace && !workspace.onboarding.completed_at) {
      throw redirect({ to: "/onboarding" });
    }

    return { missing: null };
  },
  component: SignedInApp,
});

function SignedInApp() {
  const { missing } = Route.useRouteContext();

  return (
    <AppShell>
      {missing ? (
        <NotAMember slug={missing} />
      ) : (
        <AccessRequired>
          <PageGuard>
            <PageOutlet className="flex h-full min-w-0 flex-1" />
          </PageGuard>
        </AccessRequired>
      )}
    </AppShell>
  );
}
