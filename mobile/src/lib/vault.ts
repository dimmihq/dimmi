/*
 * What the app keeps between launches, in the phone's keychain, since the
 * session cookie is in it.
 */
import * as SecureStore from "expo-secure-store";

export function readVault(key: string): string | null {
  try {
    return SecureStore.getItem(key);
  } catch {
    return null;
  }
}

export function writeVault(key: string, value: string | null) {
  if (value === null) {
    void SecureStore.deleteItemAsync(key).catch(() => undefined);
    return;
  }
  void SecureStore.setItemAsync(key, value, {
    keychainAccessible: SecureStore.AFTER_FIRST_UNLOCK_THIS_DEVICE_ONLY,
  }).catch(() => undefined);
}
