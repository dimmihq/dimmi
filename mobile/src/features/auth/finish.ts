import { router } from "expo-router";

import { isChallenge, type Me, meQuery, type SignInResult, type TwoFactorChallenge } from "@/lib/api/auth";
import { queryClient } from "@/lib/query";
import { signedIn } from "@/lib/session";
import { Store } from "@/lib/store";

/*
 * challenge is the second step the server asked for, for the page that
 * takes the code.
 */
export const challenge = new Store<TwoFactorChallenge | null>(null);

/*
 * enter opens the app for someone who just signed in, straight into their
 * workspace when they have only one.
 */
export function enter(me: Me) {
  queryClient.clear();
  queryClient.setQueryData(meQuery.queryKey, me);
  const [only, ...others] = me.workspaces;
  signedIn(only && others.length === 0 ? only.id : null);
}

/*
 * afterFirstStep goes on from a correct password or code: into the app, or
 * to the second factor.
 */
export function afterFirstStep(result: SignInResult) {
  if (isChallenge(result)) {
    challenge.set(result);
    router.push("/two-factor");
    return;
  }
  enter(result);
}
