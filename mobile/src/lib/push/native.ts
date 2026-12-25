/*
 * The part of push the phone does itself: it keeps the keys pushes are
 * encrypted for, and opens them before the app runs.
 */
import { requireNativeModule } from "expo";

export type Purpose = "notifications" | "calls";

export interface PushKeys {
  p256dh: string;
  auth: string;
}

export const native = requireNativeModule<{
  /* rings is whether calls ring on the phone's own call screen. */
  rings: boolean;
  keys(purpose: Purpose): Promise<PushKeys>;
  forget(): Promise<void>;
}>("DimmiPush");
