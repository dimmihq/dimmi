import { openBrowserAsync } from "expo-web-browser";

import { cloudServer } from "./server-address";

/*
 * openPrivacyPolicy shows dimmi's privacy policy over the app.
 */
export function openPrivacyPolicy() {
  void openBrowserAsync(`${cloudServer}/privacy`).catch(() => undefined);
}
