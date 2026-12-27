/*
 * Links to dimmi's own pages, read as the screen of the app that shows
 * the same thing.
 */
export type Place =
  | { screen: "conversation"; id: string }
  | { screen: "ticket"; id: string }
  | { screen: "inbox" }
  | { screen: "operator" };

export interface AppLink {
  /* slug names the workspace in the address. */
  slug: string;
  place: Place;
}

function placeOf([page, ...rest]: string[], query: string): Place | null {
  const id = [page, ...rest].find((part) => part && /^(conv|tkt)_[a-z0-9]+$/.test(part));
  if (id) {
    return { screen: id.startsWith("tkt_") ? "ticket" : "conversation", id };
  }
  if (page === undefined || page === "home" || page === "inbox") {
    return { screen: "inbox" };
  }
  if ((page === "operator" && rest.length === 0) || (page === "agent" && /(^|&)tab=operator(&|$)/.test(query))) {
    return { screen: "operator" };
  }

  return null;
}

/*
 * readAppLink reads a link to a page the app has a screen for on the
 * server it is signed in to, or null for any other link.
 */
export function readAppLink(href: string, server: string): AppLink | null {
  const found = /^https?:\/\/([^/?#]+)\/d\/([^/?#]+)([^?#]*)(?:\?([^#]*))?/i.exec(href);
  const host = server.replace(/^https?:\/\//, "");
  if (found?.[1]?.toLowerCase() !== host || !found[2]) {
    return null;
  }
  const place = placeOf((found[3] ?? "").split("/").filter(Boolean), found[4] ?? "");

  return place && { slug: found[2], place };
}
