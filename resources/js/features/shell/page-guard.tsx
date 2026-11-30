/*
 * Stands in for a page the person may not see, when they reach it by its
 * address rather than the sidebar, which never lists it for them. While
 * their permissions are still loading, such a page shows nothing, so it
 * never flashes up and then turns into a refusal.
 */
import { useQuery, useSuspenseQuery } from "@tanstack/react-query";
import { useNavigate, useRouterState } from "@tanstack/react-router";
import type { ReactNode } from "react";

import { Button } from "@/components/base/buttons/button";
import { meQuery } from "@/lib/api/auth";
import { callerQuery } from "@/lib/api/workspace";

import { pageAt } from "./navigation";
import { canSee, gated } from "./page-access";
import { useCurrentWorkspace } from "./workspace";

export function PageGuard({ children }: { children: ReactNode }) {
  const path = useRouterState({ select: (state) => state.location.pathname });
  const { data: me } = useSuspenseQuery(meQuery);
  const { current } = useCurrentWorkspace(me?.workspaces ?? []);
  const { data: caller, isPending } = useQuery({ ...callerQuery(current?.id ?? ""), enabled: Boolean(current) });
  const navigate = useNavigate();
  const key = pageAt(path);

  if (!gated(key) || canSee(key, caller?.member?.permissions)) {
    return <>{children}</>;
  }

  if (isPending) {
    return null;
  }

  return (
    <div role="alert" className="flex h-full min-w-0 flex-1 items-center justify-center p-6">
      <div className="flex max-w-md flex-col items-start gap-3 rounded-3xl border border-border-button-default bg-background-secondary-default p-6">
        <h1 className="text-title-3-semibold text-text-primary">You don't have access to this page</h1>
        <p className="text-body-regular text-text-secondary">
          Your role in this workspace doesn't include it. Ask an owner or admin if you need it.
        </p>
        <Button onClick={() => void navigate({ to: "/d/home" })}>Go home</Button>
      </div>
    </div>
  );
}
