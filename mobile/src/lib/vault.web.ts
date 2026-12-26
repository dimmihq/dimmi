/*
 * The browser build exists to look at screens while working on the app.
 * The browser keeps the session cookie itself, so only settings are here.
 */
export function readVault(key: string): string | null {
  return globalThis.localStorage?.getItem(key) ?? null;
}

export function writeVault(key: string, value: string | null) {
  if (value === null) {
    globalThis.localStorage?.removeItem(key);
    return;
  }
  globalThis.localStorage?.setItem(key, value);
}
