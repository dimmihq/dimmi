/*
 * Registering the phone with a server. The phone gives its token to
 * dimmi's relay, which answers with an address, and the server gets the
 * address with the keys to encrypt for, as it would from a browser. The
 * token never reaches the server, and the relay can't read what it
 * passes on.
 */
import { request } from "../api/client";
import { readVault, writeVault } from "../vault";
import type { Purpose, PushKeys } from "./native";

export interface Phone {
  kind: "apple" | "apple_call" | "google";
  token: string;
  /* development is true for a build Apple serves from its test system. */
  development: boolean;
}

interface Kept {
  relay: string;
  phone: string;
  endpoint: string;
}

const slot = (purpose: Purpose) => `dimmi.push.${purpose}`;

function kept(purpose: Purpose): Kept | null {
  try {
    return JSON.parse(readVault(slot(purpose)) ?? "null") as Kept | null;
  } catch {
    return null;
  }
}

/*
 * addressOf is where the relay reaches the phone. The relay gives a new
 * address every time it is asked, and each would be one more device to
 * the server, so the first is kept for as long as the token holds.
 */
async function addressOf(relay: string, purpose: Purpose, phone: Phone): Promise<string> {
  const known = kept(purpose);
  const name = JSON.stringify(phone);
  if (known?.relay === relay && known.phone === name) {
    return known.endpoint;
  }
  const response = await fetch(`${relay}/push/v1/phones`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: name,
    credentials: "omit",
  });
  if (!response.ok) {
    throw new Error(`the relay answered ${response.status}`);
  }
  const { endpoint } = (await response.json()) as { endpoint: string };
  writeVault(slot(purpose), JSON.stringify({ relay, phone: name, endpoint } satisfies Kept));

  return endpoint;
}

/*
 * register has the server push to the phone for the purpose. A server
 * from before the app names no relay, and can't. It answers whether the
 * server has the phone now.
 */
export async function register(purpose: Purpose, phone: Phone, keys: PushKeys, label: string): Promise<boolean> {
  const { phone_relay_url: relay } = await request<{ phone_relay_url?: string }>("GET", "/push-config");
  if (!relay) {
    return false;
  }
  const endpoint = await addressOf(relay.replace(/\/+$/, ""), purpose, phone);
  await request("POST", "/push-subscriptions", { endpoint, keys, purpose, device_label: label });

  return true;
}

export function forgetAddresses() {
  writeVault(slot("notifications"), null);
  writeVault(slot("calls"), null);
}
