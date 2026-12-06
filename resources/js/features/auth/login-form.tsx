/*
 * Signing in with a password, or by mail: the person asks for a link and
 * then either follows it or types the six-digit code it carries here.
 * A server with a captcha asks for its answer before mailing a link. A
 * company that requires its identity provider sends its people there,
 * and lets its owners around it when it is down.
 */
import { useMutation } from "@tanstack/react-query";
import { type FormEvent, useState } from "react";

import { Button } from "@/components/base/buttons/button";
import { HintText } from "@/components/base/input/hint-text";
import { Input } from "@/components/base/input/input";
import { InputOtp } from "@/components/base/input-otp/input-otp";
import { Notification } from "@/components/base/notification/notification";
import { LinkButton } from "@/features/navigation/links";
import {
  type AuthConfig,
  lookupSSO,
  type SignInResult,
  type SSOLookup,
  sendMagicLink,
  signIn,
  signInWithCode,
} from "@/lib/api/auth";
import { ApiError } from "@/lib/api/client";

import { AuthCard, AuthFooter, AuthHeader } from "./auth-frame";
import { CaptchaField } from "./captcha-field";
import { field } from "./form-data";
import { fieldError } from "./form-errors";
import { ProviderButtons } from "./provider-buttons";
import { SSOButton, SSORequired } from "./sso-sign-in";

export interface LoginFormProps {
  config: AuthConfig;
  redirect: string;
  initialError?: string | null;
  reauth?: boolean;
  onSignedIn: (result: SignInResult) => void;
  /** Swaps to signing up in place, for a page that hosts both forms, instead of opening /signup. */
  onSignUp?: () => void;
}

export function LoginForm({ config, redirect, initialError, reauth, onSignedIn, onSignUp }: LoginFormProps) {
  const [mailedTo, setMailedTo] = useState<string | null>(null);

  if (mailedTo) {
    return (
      <CodeStep
        email={mailedTo}
        onSignedIn={onSignedIn}
        onBack={() => setMailedTo(null)}
        resendFromForm={Boolean(config.captcha)}
      />
    );
  }

  return (
    <PasswordStep
      config={config}
      redirect={redirect}
      initialError={initialError}
      reauth={reauth}
      onSignedIn={onSignedIn}
      onSignUp={onSignUp}
      onMailed={setMailedTo}
    />
  );
}

function PasswordStep({
  config,
  redirect,
  initialError,
  reauth,
  onSignedIn,
  onSignUp,
  onMailed,
}: LoginFormProps & { onMailed: (email: string) => void }) {
  const [email, setEmail] = useState("");
  const [token, setToken] = useState<string | null>(null);
  const [round, setRound] = useState(0);
  const [required, setRequired] = useState<SSOLookup | null>(null);
  const [bypassing, setBypassing] = useState(false);
  const login = useMutation({
    mutationFn: (form: FormData) => signIn(field(form, "email"), field(form, "password"), reauth, bypassing),
    onSuccess: onSignedIn,
    onError: async (failure) => {
      if (failure instanceof ApiError && failure.code === "sso_required") {
        setRequired(await lookupSSO(email));
      }
    },
  });
  const link = useMutation({
    mutationFn: (to: string) => sendMagicLink(to, token ?? undefined),
    onSuccess: () => onMailed(email),
    onError: () => {
      setToken(null);
      setRound((n) => n + 1);
    },
  });
  const asksCaptcha = config.magic_link && config.captcha;
  const ssoRequired = login.error instanceof ApiError && login.error.code === "sso_required";
  const error = ssoRequired ? link.error : (login.error ?? link.error);
  const fields = ["email", "password"];
  const emailError = fieldError(error, "email", fields, "email");
  const passwordError = fieldError(error, "password", fields, "email");

  const submit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    login.mutate(new FormData(event.currentTarget));
  };

  return (
    <AuthCard>
      <AuthHeader title={reauth ? "Sign in again" : "Log in to dimmi"} />
      {initialError ? (
        <Notification status="error" title={initialError} dismissible={false} role="alert" className="mt-6 w-full" />
      ) : null}
      {required ? (
        <SSORequired lookup={required} redirect={redirect} bypassing={bypassing} onBypass={() => setBypassing(true)} />
      ) : null}
      <ProviderButtons
        providers={config.providers}
        redirect={redirect}
        action="Continue with"
        emailLabel="or sign in with email"
        reauth={reauth}
      />
      <form
        onSubmit={submit}
        onChange={() => {
          login.reset();
          link.reset();
        }}
        className="mt-5 flex flex-col gap-4"
        aria-busy={login.isPending}
      >
        <Input
          name="email"
          type="email"
          label="Email"
          placeholder="you@company.com"
          autoComplete="email"
          isRequired
          validationBehavior="aria"
          value={email}
          onChange={setEmail}
          isInvalid={Boolean(emailError)}
          errorMessage={emailError}
        />
        <Input
          name="password"
          type="password"
          label="Password"
          placeholder="Enter your password"
          autoComplete="current-password"
          isRequired
          validationBehavior="aria"
          isInvalid={Boolean(passwordError)}
          errorMessage={passwordError}
        />
        <div className="flex justify-end">
          <LinkButton to="/forgot-password">Forgot password?</LinkButton>
        </div>
        <Button type="submit" className="w-full" loading={login.isPending}>
          Sign in
        </Button>
        {asksCaptcha ? <CaptchaField key={round} captcha={asksCaptcha} onToken={setToken} /> : null}
        {config.sso_available && !reauth ? <SSOButton email={email} redirect={redirect} /> : null}
        {config.magic_link ? (
          <Button
            variant="secondary"
            className="w-full"
            loading={link.isPending}
            disabled={!email || (Boolean(asksCaptcha) && token === null)}
            onClick={() => link.mutate(email)}
          >
            Email me a sign-in link
          </Button>
        ) : null}
      </form>
      {config.signup_mode === "open" ? (
        <AuthFooter>
          New here? <SignUpLink onSignUp={onSignUp} />
        </AuthFooter>
      ) : null}
    </AuthCard>
  );
}

/*
 * SignUpLink opens the sign-up page, or swaps to signing up in place on
 * a page that hosts both forms.
 */
function SignUpLink({ onSignUp }: { onSignUp?: () => void }) {
  if (onSignUp) {
    return <LinkButton onClick={onSignUp}>Create an account</LinkButton>;
  }

  return <LinkButton to="/signup">Create an account</LinkButton>;
}

export function CodeStep({
  email,
  onSignedIn,
  onBack,
  resendFromForm = false,
}: {
  email: string;
  onSignedIn: (result: SignInResult) => void;
  onBack: () => void;
  resendFromForm?: boolean;
}) {
  const [code, setCode] = useState("");
  const verify = useMutation({
    mutationFn: (typed: string) => signInWithCode(email, typed),
    onSuccess: onSignedIn,
    onError: () => setCode(""),
  });
  const check = (typed: string) => {
    if (!verify.isPending) {
      verify.mutate(typed);
    }
  };
  const resend = useMutation({ mutationFn: () => sendMagicLink(email) });
  const codeError = fieldError(verify.error ?? resend.error, "code", ["code"], "code");

  const submit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    check(code);
  };

  return (
    <AuthCard>
      <AuthHeader
        title="Check your inbox"
        description={
          <>
            We sent a sign-in link to <span className="text-body-medium text-text-primary">{email}</span>. Open it, or
            type the code from the mail.
          </>
        }
      />
      <form onSubmit={submit} className="mt-6 flex flex-col gap-4" aria-busy={verify.isPending}>
        <div className="flex flex-col gap-1.5">
          <span className="text-body-medium text-text-secondary">Sign-in code</span>
          <InputOtp
            value={code}
            onChange={(typed) => {
              setCode(typed);
              verify.reset();
              resend.reset();
            }}
            onComplete={check}
            length={6}
            groupEvery={3}
            isInvalid={Boolean(codeError)}
            aria-label="Sign-in code"
            className="justify-start"
          />
          {codeError ? (
            <HintText isInvalid role="alert">
              {codeError}
            </HintText>
          ) : null}
        </div>
        <Button type="submit" className="w-full" loading={verify.isPending} disabled={code.length < 6}>
          Sign in
        </Button>
      </form>
      <AuthFooter>
        Code not arriving?{" "}
        <LinkButton onClick={() => (resendFromForm ? onBack() : resend.mutate())}>Send a new one</LinkButton> or{" "}
        <LinkButton onClick={onBack}>use a password</LinkButton>
      </AuthFooter>
    </AuthCard>
  );
}
