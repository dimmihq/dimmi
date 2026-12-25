/*
 * The address the browser hands a finished sign-in back on belongs to the
 * sign-in that waits for it, so it never opens a screen.
 */
export function redirectSystemPath({ path }: { path: string; initial: boolean }): string {
  return /^(dimmi:\/\/)?\/?sign-in/.test(path) ? "/" : path;
}
