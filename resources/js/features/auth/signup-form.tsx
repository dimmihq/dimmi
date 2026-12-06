/*
 * Creating an account with a name, an email and a password, or through
 * a provider. On a server that takes accounts by invitation only, the
 * page says so instead of offering a form that cannot work. A server with
 * a captcha waits for its answer before the form can be sent, and one
 * that publishes legal terms takes no account, by form or by provider,
 * until the person ticks the box that accepts them. A page that already
 * knows who is signing up, such as an install from Slack, fills the form
 * in and asks for the new workspace's name too.
 */
import { RiMailLine } from "@remixicon/react";
import { useMutation } from "@tanstack/react-query";
import { type FormEvent, useState } from "react";

import { Button } from "@/components/base/buttons/button";
import { Input } from "@/components/base/input/input";
import { ButtonLink, LinkButton } from "@/features/navigation/links";
import { type AuthConfig, type Me, signUp } from "@/lib/api/auth";

import { AuthCard, AuthFooter, AuthHeader, AuthStatus } from "./auth-frame";
import { CaptchaField } from "./captcha-field";
import { field } from "./form-data";
import { fieldError } from "./form-errors";
import { ProviderButtons } from "./provider-buttons";
import { TermsAgreement } from "./terms-agreement";
import { useAgreement } from "./use-agreement";

export interface SignupFormProps {
  config: AuthConfig;
  redirect: string;
  onSignedIn: (me: Me) => void;
  /** Starting values; a workspace value also asks for the new workspace's name. */
  initial?: { name?: string; email?: string; workspace?: string };
  /** Swaps to signing in in place, for a page that hosts both forms, instead of opening /login. */
  onSignIn?: () => void;
}

export function SignupForm({ config, redirect, onSignedIn, initial, onSignIn }: SignupFormProps) {
  const [token, setToken] = useState<string | null>(null);
  const [round, setRound] = useState(0);
  const agreement = useAgreement(config.terms);
  const register = useMutation({
    mutationFn: (form: FormData) =>
      signUp({
        name: field(form, "name"),
        email: field(form, "email"),
        password: field(form, "password"),
        ...(initial?.workspace !== undefined ? { workspace_name: field(form, "workspace_name") } : {}),
        ...(token ? { captcha_token: token } : {}),
        ...(agreement.terms ? { terms_accepted: agreement.accepted } : {}),
      }),
    onSuccess: onSignedIn,
    onError: () => {
      setToken(null);
      setRound((n) => n + 1);
    },
  });
  const waiting = Boolean(config.captcha) && token === null;
  const fields = [
    "name",
    "email",
    "password",
    "workspace_name",
    "captcha_token",
    ...(agreement.terms ? ["terms_accepted"] : []),
  ];
  const errorFor = (name: string) => fieldError(register.error, name, fields, "email");

  const submit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (agreement.confirm()) {
      register.mutate(new FormData(event.currentTarget));
    }
  };

  if (config.signup_mode !== "open") {
    return (
      <AuthStatus
        icon={RiMailLine}
        title="Signing up is by invitation"
        description="Ask someone on your team to invite you. The invitation mail has a link to join."
      >
        <ButtonLink to="/login" variant="secondary" className="mt-6 w-full">
          Back to sign in
        </ButtonLink>
      </AuthStatus>
    );
  }

  return (
    <AuthCard>
      <AuthHeader title="Create your account" />
      <ProviderButtons
        providers={config.providers}
        redirect={redirect}
        action="Sign up with"
        emailLabel="or sign up with email"
        agreement={agreement}
      />
      <form
        onSubmit={submit}
        onChange={() => register.reset()}
        className="mt-5 flex flex-col gap-4"
        aria-busy={register.isPending}
      >
        <Input
          name="name"
          label="Full name"
          placeholder="Ada Lovelace"
          autoComplete="name"
          defaultValue={initial?.name}
          isRequired
          validationBehavior="aria"
          isInvalid={Boolean(errorFor("name"))}
          errorMessage={errorFor("name")}
        />
        <Input
          name="email"
          type="email"
          label="Email"
          placeholder="you@company.com"
          autoComplete="email"
          defaultValue={initial?.email}
          hint="We use this to contact you, and never share it."
          isRequired
          validationBehavior="aria"
          isInvalid={Boolean(errorFor("email"))}
          errorMessage={errorFor("email")}
        />
        <Input
          name="password"
          type="password"
          label="Password"
          placeholder="Choose a password"
          autoComplete="new-password"
          hint={`At least ${config.password_min_length} characters.`}
          isRequired
          validationBehavior="aria"
          isInvalid={Boolean(errorFor("password"))}
          errorMessage={errorFor("password")}
        />
        {initial?.workspace !== undefined ? (
          <Input
            name="workspace_name"
            label="Workspace name"
            placeholder="Acme"
            autoComplete="organization"
            defaultValue={initial.workspace}
            isRequired
            validationBehavior="aria"
            isInvalid={Boolean(errorFor("workspace_name"))}
            errorMessage={errorFor("workspace_name")}
          />
        ) : null}
        {config.captcha ? <CaptchaField key={round} captcha={config.captcha} onToken={setToken} /> : null}
        {errorFor("captcha_token") ? (
          <p role="alert" className="text-body-2-regular text-text-error-primary">
            {errorFor("captcha_token")}
          </p>
        ) : null}
        <TermsAgreement agreement={agreement} error={errorFor("terms_accepted")} />
        <Button type="submit" className="w-full" loading={register.isPending} disabled={waiting}>
          Create account
        </Button>
      </form>
      <AuthFooter>
        Already have an account?{" "}
        {onSignIn ? <LinkButton onClick={onSignIn}>Sign in</LinkButton> : <LinkButton to="/login">Sign in</LinkButton>}
      </AuthFooter>
    </AuthCard>
  );
}
