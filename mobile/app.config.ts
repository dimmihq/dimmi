import type { ConfigContext, ExpoConfig } from "expo/config";

/*
 * Android gets its notifications through Firebase, whose settings file is
 * kept with the builds, not in this repository. A build without it works,
 * but gets no notifications.
 */
export default ({ config }: ConfigContext): ExpoConfig => ({
  ...(config as ExpoConfig),
  android: { ...config.android, googleServicesFile: process.env.GOOGLE_SERVICES_JSON },
});
