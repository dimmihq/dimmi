/*
 * A small cookie jar for one server. The app signs in the way the
 * dashboard does, with the server's session cookie, but keeps the
 * cookies itself: the phone's own jar refuses secure cookies from a
 * server on the local network, and never shows them to the realtime
 * connection.
 */
export type Cookies = Record<string, string>;

/*
 * splitCookies takes apart a Set-Cookie header that several cookies were
 * joined into. A comma starts a new cookie only when a name and an equals
 * sign follow it, since dates carry commas too.
 */
function splitCookies(header: string): string[] {
  return header.split(/,(?=\s*[!#$%&'*+\-.^_`|~0-9A-Za-z]+=)/);
}

/*
 * expired reports whether the cookie's attributes say to forget it.
 */
function expired(attributes: string[], now: number): boolean {
  for (const attribute of attributes) {
    const [name = "", ...rest] = attribute.split("=");
    const value = rest.join("=").trim();
    if (name.trim().toLowerCase() === "max-age") {
      return Number(value) <= 0;
    }
    if (name.trim().toLowerCase() === "expires" && Date.parse(value) <= now) {
      return true;
    }
  }

  return false;
}

/*
 * received returns the jar after a response's Set-Cookie header.
 */
export function received(jar: Cookies, header: string | null, now = Date.now()): Cookies {
  if (!header) {
    return jar;
  }
  const next = { ...jar };
  for (const cookie of splitCookies(header)) {
    const [pair = "", ...attributes] = cookie.split(";");
    const at = pair.indexOf("=");
    if (at < 1) {
      continue;
    }
    const name = pair.slice(0, at).trim();
    const value = pair.slice(at + 1).trim();
    if (value === "" || expired(attributes, now)) {
      delete next[name];
    } else {
      next[name] = value;
    }
  }

  return next;
}

export function cookieHeader(jar: Cookies): string {
  return Object.entries(jar)
    .map(([name, value]) => `${name}=${value}`)
    .join("; ");
}
