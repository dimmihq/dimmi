/*
 * Push notifications: asking for them, keeping the server told where the
 * phone is, and opening what a tapped one is about.
 */
import { getIosPushNotificationServiceEnvironmentAsync } from "expo-application";
import { getRecordingPermissionsAsync, PermissionStatus, requestRecordingPermissionsAsync } from "expo-audio";
import { addVoIPPushTokenUpdatedListener, getVoIPPushToken } from "expo-callkit-telecom";
import Constants from "expo-constants";
import * as Notifications from "expo-notifications";
import { usePathname } from "expo-router";
import { useEffect, useRef } from "react";
import { AppState, Platform } from "react-native";

import { readAppLink } from "../app-link";
import { session } from "../session";
import { useOpenLink } from "../use-open-link";
import { native, type Purpose } from "./native";
import { oneAtATime } from "./one-at-a-time";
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

async function tell(purpose: Purpose, kind: Phone["kind"], token: string): Promise<boolean> {
  const phone = { kind, token, development: await development() };

  return register(purpose, phone, await native.keys(purpose), Constants.deviceName ?? "Phone");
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
 * askForMicrophone asks for the microphone calls need, the first time the
 * app opens. A phone that rings while locked can't ask, and the call
 * would wait for an answer nobody can give.
 */
async function askForMicrophone() {
  const { status } = await getRecordingPermissionsAsync();
  if (status === PermissionStatus.UNDETERMINED) {
    await requestRecordingPermissionsAsync();
  }
}

/*
 * The app starting and the phone handing over its tokens each ask to
 * register, often at once. Side by side they'd each get an address from
 * the relay, so each kind goes one at a time. Calls never wait for the
 * question about notifications: an iPhone rings without asking.
 */
const registerCalls = oneAtATime(async () => {
  const ringing = getVoIPPushToken();

  return ringing !== null && tell("calls", "apple_call", ringing.token);
});

const registerNotifications = oneAtATime(async () => {
  const welcome = await allowed();
  // A phone asks one thing at a time.
  await askForMicrophone().catch(() => undefined);
  if (!welcome) {
    return false;
  }
  const { data } = await Notifications.getDevicePushTokenAsync();
  if (Platform.OS !== "android") {
    return tell("notifications", "apple", String(data));
  }

  return (await tell("notifications", "google", String(data))) && tell("calls", "google", String(data));
});

/*
 * registerPhone answers whether the server now has the phone for both.
 */
async function registerPhone(): Promise<boolean> {
  const kinds = Platform.OS === "android" ? [registerNotifications] : [registerCalls, registerNotifications];
  const told = await Promise.allSettled(kinds.map((kind) => kind()));

  return told.every((one) => one.status === "fulfilled" && one.value);
}

/*
 * usePush keeps the phone registered while somebody is signed in, and
 * opens the page of a notification they tap. Without push the app still
 * works while it is open, so a failure waits for the next time the person
 * comes back to it.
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
    let registered = false;
    const renew = () =>
      void registerPhone().then((done) => {
        registered = done;
      });
    renew();
    const renewed = [
      Notifications.addPushTokenListener(renew),
      addVoIPPushTokenUpdatedListener(renew),
      AppState.addEventListener("change", (state) => {
        if (state === "active" && !registered) {
          renew();
        }
      }),
    ];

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
