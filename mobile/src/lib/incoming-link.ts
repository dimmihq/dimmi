/*
 * incomingLink is a page of dimmi somebody opened from another app, such
 * as Mail or Slack, until the app shows it.
 */
import { useEffect } from "react";

import { Store, useStore } from "./store";
import { useOpenLink } from "./use-open-link";

export const incomingLink = new Store<string | null>(null);

export function useIncomingLink() {
  const openLink = useOpenLink();
  const link = useStore(incomingLink);
  useEffect(() => {
    if (link) {
      incomingLink.set(null);
      openLink(link);
    }
  }, [link, openLink]);
}
