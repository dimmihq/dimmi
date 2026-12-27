/*
 * How the app names itself to the server, which shows it in the person's
 * list of signed-in devices.
 */
import Constants from "expo-constants";
import { Platform } from "react-native";

const version = Constants.expoConfig?.version ?? "1.0.0";

const system =
  Platform.OS === "ios"
    ? `iPhone; CPU iPhone OS ${String(Platform.Version).replace(/\./g, "_")} like Mac OS X`
    : `Linux; Android ${Platform.OS === "android" ? (Platform.constants?.Release ?? "") : ""}; Mobile`;

export const userAgent = `dimmi/${version} (${system})`;
