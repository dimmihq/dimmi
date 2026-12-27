/*
 * Where a sign-up came from, kept for the tab from the sign-up page until
 * the recorder (./sessions) knows who signed up. The recorder sees the
 * visits to the website itself; this covers someone who opens the sign-up
 * page directly from another site or a tagged link. It holds the other
 * site's host and the link's campaign tags, never a full address. The
 * sign-up page keeps it only when the server's page names a recorder.
 */

export type Origin = { source?: string; campaign?: string; landing: string };

const key = "dimmi_origin";

/** The campaign tags the website keeps for the tab (site/src/track.ts). */
const utmKey = "dimmi_utm";

const longest = 200;

function text(value: unknown): string | undefined {
  return typeof value === "string" && value.trim() ? value.trim().slice(0, longest) : undefined;
}

function host(address: string): string {
  try {
    return new URL(address).hostname.replace(/^www\./, "");
  } catch {
    return "";
  }
}

function storedTags(): Record<string, unknown> {
  try {
    return (JSON.parse(window.sessionStorage.getItem(utmKey) ?? "{}") ?? {}) as Record<string, unknown>;
  } catch {
    return {};
  }
}

/** Keeps where the person on the sign-up page came from, the first time it knows. */
export function rememberOrigin(doc: Document = document, location: Location = window.location): void {
  const params = new URLSearchParams(location.search);
  const tags = storedTags();
  const referrer = host(doc.referrer);
  const elsewhere = referrer && referrer !== location.hostname.replace(/^www\./, "") ? referrer : undefined;
  const origin: Origin = {
    source: text(tags.utm_source) ?? text(params.get("utm_source")) ?? elsewhere,
    campaign: text(tags.utm_campaign) ?? text(params.get("utm_campaign")),
    landing: location.pathname,
  };
  try {
    if (!window.sessionStorage.getItem(key)) {
      window.sessionStorage.setItem(key, JSON.stringify(origin));
    }
  } catch {
    // A browser that keeps nothing: the sign-up still counts, without this.
  }
}

/** Forgets the origin, as when the person signs in to an account they already had. */
export function forgetOrigin(): void {
  try {
    window.sessionStorage.removeItem(key);
  } catch {
    // Nothing was kept.
  }
}

/** Returns the kept origin once, or null. */
export function takeOrigin(): Origin | null {
  try {
    const raw = window.sessionStorage.getItem(key);
    forgetOrigin();

    return raw ? (JSON.parse(raw) as Origin) : null;
  } catch {
    return null;
  }
}
