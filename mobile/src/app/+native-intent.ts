import { incomingLink } from "@/lib/incoming-link";

/*
 * redirectSystemPath decides what an address the phone hands the app
 * opens. The one a finished sign-in comes back on belongs to the sign-in
 * that waits for it, so it opens no screen. A page of dimmi waits until
 * somebody is signed in, since its workspace may not be the current one.
 */
export function redirectSystemPath({ path, initial }: { path: string; initial: boolean }): string {
  if (/^https?:/i.test(path)) {
    incomingLink.set(path);

    // An empty path leaves the person where they are.
    return initial ? "/" : "";
  }

  return /^(dimmi:\/\/)?\/?sign-in/.test(path) ? "/" : path;
}
