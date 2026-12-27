/*
 * Signing in: how the server lets people in, the grants the app sends to
 * /sessions, and who is signed in.
 */
import { queryOptions } from "@tanstack/react-query";

import { ApiError, request } from "./client";

export interface AuthConfig {
  edition?: string;
  magic_link: boolean;
  password_login?: boolean;
  mail_configured: boolean;
  captcha?: { provider: string } | null;
  sso_available?: boolean;
  capabilities?: string[];
}

export interface WorkspaceSummary {
  id: string;
  name: string;
  slug: string;
  role: string;
  logo_url?: string | null;
}

export interface Me {
  object: "me";
  user: { id: string; name: string; email: string; avatar_url: string | null };
  workspaces: WorkspaceSummary[];
}

export interface TwoFactorChallenge {
  object: "two_factor_challenge";
  methods: { method: string; preferred: boolean }[];
}

export type SignInResult = Me | TwoFactorChallenge;

export function isChallenge(result: SignInResult): result is TwoFactorChallenge {
  return result.object === "two_factor_challenge";
}

export interface SSOLookup {
  redirect_url: string | null;
  name: string | null;
  enforced: boolean;
}

export function authConfigQuery(server: string) {
  return queryOptions({
    queryKey: ["auth-config", server],
    queryFn: () => request<AuthConfig>("GET", "/auth/config"),
    staleTime: 5 * 60_000,
    retry: 1,
  });
}

export const meQuery = queryOptions({
  queryKey: ["me"],
  queryFn: () => request<Me>("GET", "/me"),
  staleTime: 60_000,
});

export function signInWithEmailCode(email: string, code: string) {
  return request<SignInResult>("POST", "/sessions", { grant: "email_code", email, code });
}

export function signInWithPassword(email: string, password: string) {
  return request<SignInResult>("POST", "/sessions", { grant: "password", email, password });
}

export function signInWithSecondFactor(method: string, code: string) {
  return request<Me>("POST", "/sessions", { grant: "two_factor", method, code });
}

/*
 * signInWithAppCode trades the code the browser handed over for a session
 * of the app's own. The verifier proves this app started the sign-in.
 */
export function signInWithAppCode(code: string, verifier: string) {
  return request<Me>("POST", "/sessions", { grant: "app_code", token: code, code_verifier: verifier });
}

/*
 * knowsApp reports whether the server is recent enough to have been built
 * with the app in mind.
 */
export function knowsApp(config: AuthConfig): boolean {
  return config.capabilities?.includes("app_sign_in") ?? false;
}

/*
 * needsWebsite reports whether only the server's website can ask for a
 * code: an older server wants a captcha first, which the app can't show.
 */
export function needsWebsite(config: AuthConfig): boolean {
  return Boolean(config.captcha) && !knowsApp(config);
}

/*
 * mailSignInCode mails a code to an address with an account. Where only
 * the website can ask for one, it leaves that to the person.
 */
export async function mailSignInCode(config: AuthConfig, email: string) {
  if (!config.magic_link || !config.mail_configured) {
    throw new ApiError(
      0,
      "no_codes",
      "This server can’t mail sign-in codes. Ask the person who runs it to turn them on.",
    );
  }
  if (!needsWebsite(config)) {
    await request<{ message: string }>("POST", "/magic-links", {
      email,
      ...(knowsApp(config) ? { sign_in_only: true } : {}),
    });
  }
}

export function lookupSSO(email: string) {
  return request<SSOLookup>("POST", "/sso-lookups", { email });
}

export function endSession() {
  return request<void>("DELETE", "/sessions/current");
}
