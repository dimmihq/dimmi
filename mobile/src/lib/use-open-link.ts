/*
 * Opening a link from a message or from Operator. What the app has a
 * screen for opens there, any other page in a browser over the app, and
 * an address or a phone number where the phone sends it.
 */
import { usePathname, useRouter } from "expo-router";
import { openBrowserAsync } from "expo-web-browser";
import { Linking } from "react-native";

import { meQuery } from "./api/auth";
import { type Place, readAppLink } from "./app-link";
import { queryClient } from "./query";
import { chooseWorkspace, session } from "./session";
import { showToast } from "./toast";

/*
 * enter moves to the workspace a link belongs to. Someone who isn't in it
 * stays where they are and hears why.
 */
async function enter(slug: string): Promise<boolean> {
  const { workspaces } = await queryClient.fetchQuery({ ...meQuery, staleTime: 60_000 });
  const theirs = workspaces.find((workspace) => workspace.slug === slug);
  if (!theirs) {
    // A renamed workspace keeps its old links. With only one to be in, it is that one.
    return workspaces.length === 1;
  }
  if (theirs.id !== session.get().workspace) {
    chooseWorkspace(theirs.id);
    showToast(`Switched to ${theirs.name}.`);
  }

  return true;
}

const sheets = /^\/(operator|details)\/([^/]+)/;

export function useOpenLink(): (href: string) => void {
  const router = useRouter();
  const path = usePathname();

  const show = (place: Place) => {
    const sheet = sheets.exec(path);
    if (sheet) {
      router.back();
    }
    if (place.screen === "inbox" || place.screen === "operator") {
      router.navigate(place.screen === "inbox" ? "/inbox" : "/operator");
      return;
    }
    const { id } = place;
    if (path === `/${place.screen}/${id}` || (place.screen === "conversation" && sheet?.[2] === id)) {
      return;
    }
    if (place.screen === "ticket") {
      router.push({ pathname: "/ticket/[id]", params: { id } });
    } else {
      router.push({ pathname: "/conversation/[id]", params: { id } });
    }
  };

  return (href) => {
    const link = readAppLink(href, session.get().server);
    if (link) {
      void enter(link.slug)
        .then((there) => (there ? show(link.place) : showToast("That link is in a workspace you aren’t in.")))
        .catch(() => showToast("Couldn’t open the link. Try again in a moment."));
    } else if (/^https?:/i.test(href)) {
      void openBrowserAsync(href).catch(() => undefined);
    } else {
      void Linking.openURL(href).catch(() => undefined);
    }
  };
}
