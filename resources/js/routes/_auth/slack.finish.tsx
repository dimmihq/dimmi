import { useSuspenseQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";

import { SlackInstallPage } from "@/features/auth/slack-install";
import { authConfigQuery, meQuery } from "@/lib/api/auth";

interface SlackFinishSearch {
  error?: string;
}

export const Route = createFileRoute("/_auth/slack/finish")({
  validateSearch: (search: Record<string, unknown>): SlackFinishSearch => ({
    error: typeof search.error === "string" ? search.error : undefined,
  }),
  component: SlackFinishRoute,
});

function SlackFinishRoute() {
  const { error } = Route.useSearch();
  const { data: config } = useSuspenseQuery(authConfigQuery);
  const { data: me } = useSuspenseQuery(meQuery);

  return <SlackInstallPage config={config} me={me} error={error} />;
}
