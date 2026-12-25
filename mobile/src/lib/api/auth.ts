/*
 * Signing in: how the server lets people in, the grants the app sends to
 * /sessions, and who is signed in.
 */
import { queryOptions } from "@tanstack/react-query";

import { request } from "./client";

export interface AuthConfig {
  magic_link: boolean;
  mail_configured: boolean;
  providers: { key: string; name: string; redirect_url: string }[];
  captcha?: { provider: string } | null;
  sso_available?: boolean;
  capabilities?: string[];
}

export interface WorkspaceSummary {
  id: string;
  name: string;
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

export function signInWithPassword(email: string, password: string) {
  return request<SignInResult>("POST", "/sessions", { grant: "password", email, password });
}

export function signInWithEmailCode(email: string, code: string) {
  return request<SignInResult>("POST", "/sessions", { grant: "email_code", email, code });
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

export function mailSignInCode(email: string) {
  return request<{ message: string }>("POST", "/magic-links", { email });
}

export function lookupSSO(email: string) {
  return request<SSOLookup>("POST", "/sso-lookups", { email });
}

export function endSession() {
  return request<void>("DELETE", "/sessions/current");
}
