/*
 * What the messenger needs to know about calls before one starts: whether
 * this page may hold one, and the way to the rest. The call itself is a
 * chunk of its own, loaded only when a visitor presses the call button.
 */
import type { Calls } from "./call_parts";
import type { Live } from "./live";

let loading: Promise<typeof import("./call_parts")> | undefined;
let calls: Calls | undefined;

/*
 * canCall reports whether this page may hold a call: the browser can, and
 * the page is served securely, since browsers keep the microphone from any
 * other.
 */
export function canCall(win: Window = window): boolean {
  return Boolean(win.isSecureContext && "mediaDevices" in win.navigator && "AudioWorkletNode" in win);
}

/*
 * ongoing is the call on this page, if there is one.
 */
export function ongoing(): Calls | undefined {
  return calls?.active ? calls : undefined;
}

/*
 * startCall opens a call in the open conversation, or in a new one.
 */
export async function startCall(live: Live | undefined, root: ShadowRoot, fresh: boolean): Promise<void> {
  if (ongoing()) {
    return;
  }
  loading ??= import("./call_parts");
  const { Calls: Started } = await loading;
  if (!ongoing()) {
    calls = new Started(root, live, fresh ? undefined : live?.openId);
    await calls.start();
  }
}

/*
 * drawCall puts the call back after the messenger was drawn again.
 */
export function drawCall(): void {
  calls?.draw();
}
