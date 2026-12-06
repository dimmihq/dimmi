/*
 * Finishing an install started from Slack's own site, such as the Slack
 * Marketplace's install button. Slack sends the browser back here with
 * the install waiting for a workspace. Someone signed out signs up, with
 * their name, email and the new workspace's name taken from Slack, or
 * signs in. Someone signed in who manages integrations in one workspace
 * gets the install there at once; with several, they pick one. The page
 * then opens the workspace's Slack settings, connected.
 */
import { RiErrorWarningLine, RiMailLine, RiTimeLine } from "@remixicon/react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useEffect, useRef, useState } from "react";

import { Button } from "@/components/base/buttons/button";
import { Input } from "@/components/base/input/input";
import { RadioGroup } from "@/components/base/radio/radio";
import { RadioCard } from "@/components/base/radio/radio-card";
import { ButtonLink } from "@/features/navigation/links";
import { rememberWorkspace } from "@/features/shell/workspace";
import type { AuthConfig, Me } from "@/lib/api/auth";
import { ApiError } from "@/lib/api/client";
import {
  attachPendingIntegration,
  type PendingIntegration,
  type PendingIntegrationWorkspace,
  pendingIntegrationQuery,
  pendingIntegrationWorkspacesQuery,
} from "@/lib/api/integrations";
import { createWorkspace } from "@/lib/api/workspace";

import { AuthCard, AuthHeader, AuthStatus } from "./auth-frame";
import { LoginForm } from "./login-form";
import { SignupForm } from "./signup-form";
import { useSignedIn } from "./use-signed-in";

const provider = "slack";
const here = "/slack/finish";
const installAgain = "/slack/install";

/*
 * stops explain each reason the install stopped, from Slack's return or
 * from attaching it.
 */
const stops: Record<string, { title: string; description: string }> = {
  denied: { title: "Install cancelled", description: "You cancelled at Slack, so nothing was installed." },
  enterprise_install_unsupported: {
    title: "Install on one workspace",
    description: "dimmi connects one Slack workspace at a time. Install it on a workspace, not the whole organization.",
  },
  integration_account_taken: {
    title: "Already connected",
    description: "This Slack workspace is connected to another dimmi workspace. Ask someone there to invite you.",
  },
  integration_pending_missing: {
    title: "This install expired",
    description: "Installs from Slack wait an hour for a workspace. Install the app again to carry on.",
  },
  integration_provider_error: {
    title: "Slack didn't finish",
    description: "Slack didn't finish the install. Try again.",
  },
};

function stopOf(code: string) {
  return stops[code] ?? { title: "Something went wrong", description: "The install didn't finish. Try again." };
}

export interface SlackInstallPageProps {
  config: AuthConfig;
  me: Me | null;
  error?: string;
}

export function SlackInstallPage({ config, me, error }: SlackInstallPageProps) {
  const pending = useQuery({ ...pendingIntegrationQuery(provider), enabled: !error });

  if (error) {
    return <Stopped code={error} />;
  }

  if (pending.isPending) {
    return <Waiting />;
  }

  if (pending.error) {
    return <Stopped code={pending.error instanceof ApiError ? pending.error.code : ""} />;
  }

  if (!me) {
    return pending.data.taken ? (
      <Stopped code="integration_account_taken" />
    ) : (
      <Join config={config} install={pending.data} />
    );
  }

  return <Choose me={me} install={pending.data} />;
}

function Waiting() {
  return (
    <AuthCard>
      <AuthHeader title="Connecting Slack" description="One moment." />
    </AuthCard>
  );
}

function Stopped({ code }: { code: string }) {
  const stop = stopOf(code);

  return (
    <AuthStatus icon={code === "integration_pending_missing" ? RiTimeLine : RiErrorWarningLine} tone="error" {...stop}>
      <ButtonLink href={installAgain} variant="secondary" className="mt-6 w-full">
        Install again
      </ButtonLink>
    </AuthStatus>
  );
}

/*
 * Join signs a signed-out person up, or in, and comes back here.
 */
function Join({ config, install }: { config: AuthConfig; install: PendingIntegration }) {
  const [signingIn, setSigningIn] = useState(false);
  const onSignedIn = useSignedIn(here);

  if (signingIn) {
    return <LoginForm config={config} redirect={here} onSignedIn={onSignedIn} onSignUp={() => setSigningIn(false)} />;
  }

  return (
    <SignupForm
      config={config}
      redirect={here}
      onSignedIn={onSignedIn}
      onSignIn={() => setSigningIn(true)}
      initial={{ name: install.name, email: install.email, workspace: install.account_name }}
    />
  );
}

/*
 * Choose attaches the install to the one workspace the person manages
 * integrations in, or lets them pick, or make one when they have none.
 */
function Choose({ me, install }: { me: Me; install: PendingIntegration }) {
  const workspaces = useQuery(pendingIntegrationWorkspacesQuery(provider));
  const [picked, setPicked] = useState<string | null>(null);
  const attach = useAttach();
  const started = useRef(false);
  const only = workspaces.data?.length === 1 ? workspaces.data[0] : null;

  useEffect(() => {
    if (only && !started.current) {
      started.current = true;
      attach.mutate(only);
    }
  }, [only, attach]);

  if (workspaces.isPending) {
    return <Waiting />;
  }

  if (workspaces.error) {
    return <Stopped code={workspaces.error instanceof ApiError ? workspaces.error.code : ""} />;
  }

  if (attach.error) {
    return <AttachFailed error={attach.error} me={me} onRetry={() => attach.mutate(attach.variables)} />;
  }

  if (only || attach.isPending || attach.isSuccess) {
    return <Waiting />;
  }

  if (workspaces.data.length === 0) {
    return install.taken ? (
      <Stopped code="integration_account_taken" />
    ) : (
      <Create install={install} onCreated={attach.mutate} />
    );
  }

  const choice = workspaces.data.find((w) => w.id === picked) ?? null;

  return (
    <AuthCard>
      <AuthHeader
        title={`Connect ${install.account_name}`}
        description="Pick the dimmi workspace this Slack workspace works with."
      />
      <RadioGroup aria-label="Workspace" value={picked} onChange={setPicked} className="mt-5 gap-2">
        {workspaces.data.map((w) => (
          <RadioCard key={w.id} value={w.id} title={w.name} />
        ))}
      </RadioGroup>
      <Button className="mt-5 w-full" disabled={!choice} onClick={() => choice && attach.mutate(choice)}>
        Connect Slack
      </Button>
    </AuthCard>
  );
}

/*
 * Create makes a workspace, named after the Slack workspace to start
 * with, for someone signed in who has none they manage.
 */
function Create({
  install,
  onCreated,
}: {
  install: PendingIntegration;
  onCreated: (w: PendingIntegrationWorkspace) => void;
}) {
  const queryClient = useQueryClient();
  const create = useMutation({
    mutationFn: (name: string) => createWorkspace(name),
    onSuccess: async (w) => {
      await queryClient.invalidateQueries();
      onCreated({ id: w.id, object: "workspace", name: w.name, slug: w.slug });
    },
  });

  const submit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    create.mutate(String(new FormData(event.currentTarget).get("name") ?? ""));
  };

  return (
    <AuthCard>
      <AuthHeader
        title={`Connect ${install.account_name}`}
        description="You don't manage integrations in any dimmi workspace yet. Make one for your team."
      />
      <form onSubmit={submit} className="mt-5 flex flex-col gap-4" aria-busy={create.isPending}>
        <Input
          name="name"
          label="Workspace name"
          defaultValue={install.account_name}
          isRequired
          validationBehavior="aria"
          isInvalid={Boolean(create.error)}
          errorMessage={create.error?.message}
        />
        <Button type="submit" className="w-full" loading={create.isPending}>
          Create workspace
        </Button>
      </form>
    </AuthCard>
  );
}

function AttachFailed({ error, me, onRetry }: { error: Error; me: Me; onRetry: () => void }) {
  if (error instanceof ApiError && error.code === "email_unverified") {
    return (
      <AuthStatus
        icon={RiMailLine}
        title="Verify your email first"
        description={`Open the link we sent to ${me.user.email}, then come back to this page. The install waits for an hour.`}
      >
        <Button variant="secondary" className="mt-6 w-full" onClick={onRetry}>
          I've verified it
        </Button>
      </AuthStatus>
    );
  }

  if (error instanceof ApiError && error.code === "forbidden") {
    return (
      <AuthStatus
        icon={RiErrorWarningLine}
        tone="error"
        title="Ask an admin"
        description="You can't manage integrations in that workspace. Ask an admin to install Slack."
      />
    );
  }

  return <Stopped code={error instanceof ApiError ? error.code : ""} />;
}

/*
 * useAttach attaches the install to the workspace, then opens its Slack
 * settings, connected.
 */
function useAttach() {
  return useMutation({
    mutationFn: async (w: PendingIntegrationWorkspace) => ({
      w,
      installed: await attachPendingIntegration(provider, w.id),
    }),
    onSuccess: ({ w, installed }) => {
      rememberWorkspace(w.id);
      const query = new URLSearchParams({ connected: installed.id }).toString();
      window.location.assign(`/d/${w.slug}/settings/integrations/${installed.id}?${query}`);
    },
  });
}
