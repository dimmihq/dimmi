import { enter } from "@/features/auth/finish";
import { type AuthConfig, authConfigQuery, knowsApp, lookupSSO } from "@/lib/api/auth";
import { signInInBrowser } from "@/lib/browser-sign-in";
import { queryClient } from "@/lib/query";

/*
 * unlessCompany signs in through the company of an address that requires
 * single sign-on, since the server accepts nothing else from it. Any other
 * address goes on to the way in the person chose.
 */
export async function unlessCompany(server: string, address: string, signIn: (auth: AuthConfig) => Promise<void>) {
  const auth = await queryClient.fetchQuery(authConfigQuery(server));
  const sso = auth.sso_available && knowsApp(auth) ? await lookupSSO(address) : null;
  if (!sso?.enforced || !sso.redirect_url) {
    await signIn(auth);
    return;
  }
  const me = await signInInBrowser(sso.redirect_url);
  if (me) {
    enter(me);
  }
}
