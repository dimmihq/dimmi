/*
 * Session recordings of the dashboard. The server's page names a kimmi
 * recorder and its project's public key; a page that names none records
 * nothing, as in development, tests and any server whose operator named no
 * recorder. The recorder loads from its own host only once the dashboard
 * knows who is signed in and in which workspace. It names the teammate by
 * workspace and user id, as "ws_1:usr_42", so each workspace's recordings
 * stand apart, and learns the workspace's name: never the teammate's name
 * or email, never anything about customers. What text and inputs it masks
 * is set in its project. Signing out stops it.
 *
 * The recorder also learns what the teammate does, by name alone, such as
 * "reply_sent" (./activity), and where a sign-up came from (./origin).
 */
import { takeOrigin } from "./origin";

export type Recorder = { host: string; key: string };

/** The signed-in teammate and the workspace they are in. */
export type Teammate = {
  id: string;
  workspace: { id: string; name: string };
};

type Traits = { [key: string]: unknown };

type Kimmi = {
  identify(id: string, traits?: Traits): void;
  track?(name: string, props?: Traits): void;
  stop(): void;
};

declare global {
  interface Window {
    kimmi?: Kimmi;
  }
}

/** The recorder the page names, or none. */
export function readRecorder(doc: Document = document): Recorder | null {
  const meta = (name: string) =>
    doc.querySelector<HTMLMetaElement>(`meta[name="dimmi-sessions-${name}"]`)?.content ?? "";
  const host = meta("host");
  const key = meta("key");
  if (!host || !key) {
    return null;
  }

  try {
    const url = new URL(host);

    return url.protocol === "https:" || url.protocol === "http:" ? { host: url.origin, key } : null;
  } catch {
    return null;
  }
}

/** The member the recorder names once it has loaded. */
let member: Teammate | null = null;

/** Who the running recorder last named, so a repeat names no one twice. */
let named = "";

/** What happened before the recorder had loaded, oldest first. */
const waiting: { name: string; props?: Traits }[] = [];

/** How many events wait for the recorder at most; later ones are dropped. */
const longestWait = 50;

function identify(kimmi: Kimmi, teammate: Teammate): void {
  const { id, workspace } = teammate;
  const key = JSON.stringify([id, workspace.id, workspace.name]);
  if (key === named) {
    return;
  }
  named = key;
  kimmi.identify(`${workspace.id}:${id}`, {
    userId: id,
    workspaceId: workspace.id,
    workspaceName: workspace.name,
  });

  const origin = takeOrigin();
  if (origin) {
    kimmi.track?.("signed_up", origin);
  }
  for (const event of waiting.splice(0)) {
    kimmi.track?.(event.name, event.props);
  }
}

/**
 * Tells the recorder the signed-in teammate did something. Names and plain
 * settings only: never a person, a customer or anything they wrote. Without
 * a recorder nothing happens.
 */
export function trackSession(name: string, props?: Traits, win: Window = window, doc: Document = document): void {
  if (win.kimmi && named) {
    win.kimmi.track?.(name, props);
  } else if (readRecorder(doc) && waiting.length < longestWait) {
    waiting.push({ name, props });
  }
}

/**
 * Records the signed-in member's sessions when the page names a recorder,
 * loading it the first time and naming the member, again whenever they or
 * their workspace change.
 */
export function recordSession(teammate: Teammate, doc: Document = document, win: Window = window): void {
  const recorder = readRecorder(doc);
  if (!recorder || !teammate.id || !teammate.workspace.id) {
    return;
  }

  member = teammate;
  if (win.kimmi) {
    identify(win.kimmi, teammate);
    return;
  }
  if (doc.querySelector("script[data-dimmi-sessions]")) {
    return;
  }

  const script = doc.createElement("script");
  script.src = `${recorder.host}/kimmi.js`;
  script.async = true;
  script.dataset.key = recorder.key;
  script.dataset.host = recorder.host;
  script.dataset.dimmiSessions = "";
  script.addEventListener(
    "load",
    () => {
      if (!win.kimmi) {
        return;
      }
      if (member) {
        identify(win.kimmi, member);
      } else {
        win.kimmi.stop();
      }
    },
    { once: true },
  );
  doc.head.append(script);
}

/** Stops recording, as when the member signs out. */
export function stopRecording(win: Window = window): void {
  member = null;
  named = "";
  waiting.length = 0;
  win.kimmi?.stop();
}
