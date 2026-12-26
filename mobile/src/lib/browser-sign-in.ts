/*
 * Signing in through the phone's browser, for everything that has to
 * happen there: Google, GitHub, a company's single sign-on, and emailed
 * links on servers that ask for a captcha. The browser signs in and hands
 * the app a code that works once, within two minutes, and only together with a
 * secret this app never lets out of its hands.
 */
import * as Crypto from "expo-crypto";
import * as WebBrowser from "expo-web-browser";

import { signInWithAppCode } from "./api/auth";
import { ApiError } from "./api/client";
import { session } from "./session";

const returnAddress = "dimmi://sign-in";

function urlSafe(base64: string): string {
  return base64.replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
}

function randomText(): string {
  return Array.from(Crypto.getRandomBytes(32), (byte) => byte.toString(16).padStart(2, "0")).join("");
}

/*
 * browserAddress is where the browser starts: a page of the server that,
 * once the person is signed in, goes on to the page that hands over to
 * the app.
 */
export function browserAddress(server: string, start: string, challenge: string, state: string): string {
  const after = `/login/app?challenge=${challenge}&state=${state}`;
  const url = start.startsWith("http") ? start : `${server}${start}`;

  return `${url}${url.includes("?") ? "&" : "?"}redirect=${encodeURIComponent(after)}`;
}

/*
 * signInInBrowser signs in through a page of the server, such as a
 * provider's redirect. It returns null when the person closed the browser
 * before finishing.
 */
export async function signInInBrowser(start: string) {
  const { server } = session.get();
  const verifier = randomText();
  const state = randomText();
  const digest = await Crypto.digestStringAsync(Crypto.CryptoDigestAlgorithm.SHA256, verifier, {
    encoding: Crypto.CryptoEncoding.BASE64,
  });
  const result = await WebBrowser.openAuthSessionAsync(
    browserAddress(server, start, urlSafe(digest), state),
    returnAddress,
  );
  if (result.type !== "success") {
    return null;
  }
  const answer = new URL(result.url).searchParams;
  const code = answer.get("code");
  if (!code || answer.get("state") !== state) {
    throw new ApiError(0, "sign_in_mismatch", "That sign-in didn’t finish. Try again.");
  }

  return signInWithAppCode(code, verifier);
}
