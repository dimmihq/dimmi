/*
 * Which dimmi the app talks to: dimmi Cloud, or a server a team hosts
 * itself.
 */
export const cloudServer = "https://trydimmi.com";

/*
 * isLocal reports whether a host is on this machine or its network, where
 * servers rarely have a certificate.
 */
function isLocal(host: string): boolean {
  const name = host.replace(/:\d+$/, "");

  return (
    name === "localhost" ||
    name.endsWith(".local") ||
    /^(127|10)\.\d+\.\d+\.\d+$/.test(name) ||
    /^192\.168\.\d+\.\d+$/.test(name) ||
    /^172\.(1[6-9]|2\d|3[01])\.\d+\.\d+$/.test(name)
  );
}

/*
 * readServer turns what a person typed into a server's address, or null
 * when it names none. Without a scheme it means https, except on the
 * local network. Only the origin is kept, and plain http is refused
 * anywhere else, since the session would travel in the open.
 */
export function readServer(typed: string): string | null {
  const text = typed.trim();
  if (text === "") {
    return null;
  }
  const scheme = /^([a-z][a-z0-9+.-]*):\/\//i.exec(text)?.[1]?.toLowerCase();
  const rest = scheme ? text.slice(scheme.length + 3) : text;
  const host = (rest.split(/[/?#]/)[0] ?? "").toLowerCase();
  if (!/^(\[[0-9a-f:]+\]|[a-z0-9.-]+)(:\d{1,5})?$/.test(host)) {
    return null;
  }
  const local = isLocal(host);
  if (scheme && scheme !== "https" && !(scheme === "http" && local)) {
    return null;
  }
  if (!local && !host.includes(".")) {
    return null;
  }

  return `${scheme ?? (local ? "http" : "https")}://${host}`;
}

/*
 * serverName is how the app shows a server: its host.
 */
export function serverName(server: string): string {
  return server.replace(/^https?:\/\//, "");
}
