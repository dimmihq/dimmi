/*
 * Who the app is signed in as and where: the server, its cookies, and the
 * workspace the person works in. Kept in the keychain, so opening the app
 * again carries on where they left off.
 */
import { Platform } from "react-native";

import { type Cookies, cookieHeader, received } from "./cookies";
import { cloudServer } from "./server-address";
import { Store, useStore } from "./store";
import { readVault, writeVault } from "./vault";

export interface Session {
  server: string;
  signedIn: boolean;
  workspace: string | null;
}

const keys = { server: "dimmi.server", cookies: "dimmi.cookies", workspace: "dimmi.workspace", signedIn: "dimmi.in" };

/* A browser keeps its own cookies and may only call the server its page came from. */
const inBrowser = Platform.OS === "web";

function readCookies(): Cookies {
  try {
    return JSON.parse(readVault(keys.cookies) ?? "{}") as Cookies;
  } catch {
    return {};
  }
}

let cookies: Cookies = readCookies();

export const session = new Store<Session>({
  server: inBrowser ? (globalThis.location?.origin ?? cloudServer) : (readVault(keys.server) ?? cloudServer),
  signedIn: readVault(keys.signedIn) === "yes",
  workspace: readVault(keys.workspace),
});

export function useSession(): Session {
  return useStore(session);
}

/*
 * cookiesToSend is the Cookie header for the server, empty when there is
 * none or the browser adds it.
 */
export function cookiesToSend(): string {
  return inBrowser ? "" : cookieHeader(cookies);
}

/*
 * keepCookies takes in what a response set. A response from a server the
 * person has since left is ignored.
 */
export function keepCookies(server: string, header: string | null) {
  if (inBrowser || server !== session.get().server) {
    return;
  }
  const next = received(cookies, header);
  if (next !== cookies) {
    cookies = next;
    writeVault(keys.cookies, JSON.stringify(cookies));
  }
}

function forgetCookies() {
  cookies = {};
  writeVault(keys.cookies, null);
}

/*
 * chooseServer points the app at a server. Another server's cookies never
 * reach it.
 */
export function chooseServer(server: string) {
  if (inBrowser || server === session.get().server) {
    return;
  }
  forgetCookies();
  writeVault(keys.server, server);
  session.set({ server, signedIn: false, workspace: null });
}

export function signedIn(workspace: string | null) {
  writeVault(keys.signedIn, "yes");
  chooseWorkspace(workspace, true);
}

export function chooseWorkspace(workspace: string | null, isSignedIn = session.get().signedIn) {
  writeVault(keys.workspace, workspace);
  session.set({ ...session.get(), signedIn: isSignedIn, workspace });
}

export function signedOut() {
  forgetCookies();
  writeVault(keys.signedIn, null);
  writeVault(keys.workspace, null);
  session.set({ ...session.get(), signedIn: false, workspace: null });
}
