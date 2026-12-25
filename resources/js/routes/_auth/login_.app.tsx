import { createFileRoute, redirect } from "@tanstack/react-router";

import { AppSignInPage } from "@/features/auth/app-sign-in-page";
import { currentUser } from "@/lib/session";

interface AppSignInSearch {
  challenge: string;
  state: string;
}

const text = (value: unknown) => (typeof value === "string" || typeof value === "number" ? String(value) : "");

export const Route = createFileRoute("/_auth/login_/app")({
  validateSearch: (search: Record<string, unknown>): AppSignInSearch => ({
    challenge: text(search.challenge),
    state: text(search.state),
  }),
  beforeLoad: async ({ context, location }) => {
    const me = await currentUser(context.queryClient);
    if (!me) {
      throw redirect({ to: "/login", search: { redirect: location.href } });
    }

    return { me };
  },
  component: AppSignInRoute,
});

function AppSignInRoute() {
  const { challenge, state } = Route.useSearch();
  const { me } = Route.useRouteContext();

  return <AppSignInPage challenge={challenge} state={state} user={me.user} />;
}
