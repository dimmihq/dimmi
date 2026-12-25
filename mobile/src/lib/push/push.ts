/*
 * Push notifications: asking for them, keeping the server told where the
 * phone is, and opening what a tapped one is about.
 */
import { getIosPushNotificationServiceEnvironmentAsync } from "expo-application";
import { addVoIPPushTokenUpdatedListener, getVoIPPushToken } from "expo-callkit-telecom";
import Constants from "expo-constants";
import * as Notifications from "expo-notifications";
import { usePathname } from "expo-router";
import { useEffect, useRef } from "react";
import { Platform } from "react-native";

import { readAppLink } from "../app-link";
import { session } from "../session";
import { useOpenLink } from "../use-open-link";
import { native, type Purpose } from "./native";
import { forgetAddresses, type Phone, register } from "./register";

/* onScreen is the page the person has open, which needs no banner. */
let onScreen = "";

Notifications.setNotificationHandler({
  handleNotification: async ({ request }) => {
    const link = readAppLink(urlOf(request) ?? "", session.get().server);
    const place = link?.place;
    const open = place !== undefined && "id" in place && onScreen === `/${place.screen}/${place.id}`;

    return { shouldShowBanner: !open, shouldShowList: !open, shouldPlaySound: !open, shouldSetBadge: false };
  },
});

function urlOf({ content }: Notifications.NotificationRequest): string | null {
  const url = content.data?.url;

  return typeof url === "string" && url !== "" ? url : null;
}

/*
 * development is whether Apple serves this build from its test system.
 */
async function development(): Promise<boolean> {
  if (Platform.OS !== "ios") {
    return false;
  }

  return !native.rings || (await getIosPushNotificationServiceEnvironmentAsync()) === "development";
}

async function tell(purpose: Purpose, kind: Phone["kind"], token: string) {
  const phone = { kind, token, development: await development() };
  await register(purpose, phone, await native.keys(purpose), Constants.deviceName ?? "Phone");
}

async function allowed(): Promise<boolean> {
  if (Platform.OS === "android") {
    await Notifications.setNotificationChannelAsync("inbox", {
      name: "Inbox",
      importance: Notifications.AndroidImportance.HIGH,
    });
  }
  const { granted, canAskAgain } = await Notifications.getPermissionsAsync();

  return granted || (canAskAgain && (await Notifications.requestPermissionsAsync()).granted);
}

/*
 * registerPhone registers for notifications if the person allows them, and
 * for calls, which an iPhone rings for without asking.
 */
async function registerPhone() {
  const android = Platform.OS === "android";
  const ringing = getVoIPPushToken();
  if (ringing && !android) {
    await tell("calls", "apple_call", ringing.token);
  }
  if (await allowed()) {
    const { data } = await Notifications.getDevicePushTokenAsync();
    await tell("notifications", android ? "google" : "apple", String(data));
    if (android) {
      await tell("calls", "google", String(data));
    }
  }
}

/*
 * Without push the app still works while it is open, so a failure waits
 * for the next time the app opens.
 */
const quietly = () => void registerPhone().catch(() => undefined);

/*
 * usePush keeps the phone registered while somebody is signed in, and
 * opens the page of a notification they tap.
 */
export function usePush() {
  const openLink = useOpenLink();
  const latest = useRef(openLink);
  const path = usePathname();
  useEffect(() => {
    latest.current = openLink;
    onScreen = path;
  });

  useEffect(() => {
    quietly();
    const renewed = [Notifications.addPushTokenListener(quietly), addVoIPPushTokenUpdatedListener(quietly)];

    return () => {
      for (const listener of renewed) {
        listener.remove();
      }
    };
  }, []);

  const tapped = Notifications.useLastNotificationResponse();
  useEffect(() => {
    const url = tapped && urlOf(tapped.notification.request);
    if (url) {
      Notifications.clearLastNotificationResponse();
      latest.current(url);
    }
  }, [tapped]);
}

/*
 * forgetPhone makes pushes for whoever was signed in unreadable, and
 * takes down those already shown.
 */
export async function forgetPhone() {
  forgetAddresses();
  await Promise.all([native.forget(), Notifications.dismissAllNotificationsAsync()]);
}
