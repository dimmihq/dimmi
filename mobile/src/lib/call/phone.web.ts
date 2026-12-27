/*
 * A browser has no call screen of its own, so the app rings by itself.
 */
export type { PhoneEnding } from "./phone";

export const rings = false;

export function listenToPhone() {
  // Nothing to hear.
}

export function ringPhone() {
  // The app rings.
}

export function phoneConnected() {
  // Nobody to tell.
}

export function phoneOver() {
  // Nobody to tell.
}

export function phoneMuted() {
  // Nobody to tell.
}

export function phoneSpeaker() {
  // Nothing to move.
}
