/*
 * The last step of signing in to the mobile app through the browser. The
 * person sees who they are signed in as and agrees before the app gets
 * in, so an app that opens the browser by itself gets nothing. Someone
 * signed in as the wrong person here signs in as another.
 */
import { useMutation } from "@tanstack/react-query";

import { Button } from "@/components/base/buttons/button";
import { LinkButton } from "@/features/navigation/links";
import { handOverSignIn, type User } from "@/lib/api/auth";

import { AuthCard, AuthFooter, AuthHeader } from "./auth-frame";

export interface AppSignInPageProps {
  challenge: string;
  state: string;
  user: Pick<User, "name" | "email">;
  /** Opens the app. Tests replace it. */
  open?: (address: string) => void;
}

export function AppSignInPage({
  challenge,
  state,
  user,
  open = (address) => window.location.assign(address),
}: AppSignInPageProps) {
  const handOver = useMutation({
    mutationFn: () => handOverSignIn(challenge, state),
    onSuccess: ({ redirect_to }) => open(redirect_to),
  });
  const again = `/login/app?${new URLSearchParams({ challenge, state }).toString()}`;

  return (
    <AuthCard>
      <AuthHeader
        title="Log in to the mobile app"
        description={
          <>
            You are signed in as <span className="text-body-medium text-text-primary">{user.email}</span>. Only continue
            if you just opened this page from the dimmi app on this phone.
          </>
        }
      />
      {handOver.error ? (
        <p role="alert" className="mt-4 text-body-2-regular text-text-error-primary">
          {handOver.error.message}
        </p>
      ) : null}
      <Button className="mt-6 w-full" loading={handOver.isPending} onClick={() => handOver.mutate()}>
        Continue as {user.name}
      </Button>
      <AuthFooter>
        Not you?{" "}
        <LinkButton to={`/login?${new URLSearchParams({ reauth: "1", redirect: again }).toString()}`}>
          Use another account
        </LinkButton>
      </AuthFooter>
    </AuthCard>
  );
}
