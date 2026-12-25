/*
 * The browser build exists to check screens, so its calls have no sound.
 */
export async function openMicrophone(): Promise<never> {
  throw new Error("calls need a phone");
}

export async function connectionTo(): Promise<never> {
  throw new Error("calls need a phone");
}

export async function loudspeaker() {
  // Nothing to move.
}

export async function hear(): Promise<() => void> {
  return () => undefined;
}

export async function letGo() {
  // Nothing was opened.
}
