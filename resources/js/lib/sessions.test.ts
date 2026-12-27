import { rememberOrigin } from "./origin";
import { readRecorder, recordSession, stopRecording, trackSession } from "./sessions";

function page(meta: Record<string, string>): Document {
  const doc = document.implementation.createHTMLDocument();
  for (const [name, content] of Object.entries(meta)) {
    const tag = doc.createElement("meta");
    tag.name = `dimmi-sessions-${name}`;
    tag.content = content;
    doc.head.append(tag);
  }

  return doc;
}

const named = { host: "https://sessions.example.com/", key: "km_pub_0123abcd" };

// The signed-in user as the app holds them, name and email included: neither may reach the recorder.
const ada = {
  id: "usr_42",
  name: "Ada Lovelace",
  email: "ada@example.com",
  workspace: { id: "ws_1", name: "Acme" },
};
const adaTraits = { userId: "usr_42", workspaceId: "ws_1", workspaceName: "Acme" };

function recorderScripts(doc: Document): HTMLScriptElement[] {
  return [...doc.querySelectorAll<HTMLScriptElement>("script[data-dimmi-sessions]")];
}

afterEach(() => {
  stopRecording();
  delete window.kimmi;
  window.sessionStorage.clear();
});

describe("readRecorder", () => {
  it("reads the recorder's origin and key the page names", () => {
    expect(readRecorder(page(named))).toEqual({ host: "https://sessions.example.com", key: "km_pub_0123abcd" });
  });

  it("records nothing when the page names no recorder, or only half of one", () => {
    expect(readRecorder(page({}))).toBeNull();
    expect(readRecorder(page({ host: named.host }))).toBeNull();
    expect(readRecorder(page({ key: named.key }))).toBeNull();
  });

  it("refuses a host that is not a web address", () => {
    expect(readRecorder(page({ host: "javascript:alert(1)", key: named.key }))).toBeNull();
    expect(readRecorder(page({ host: "sessions.example.com", key: named.key }))).toBeNull();
  });
});

describe("recordSession", () => {
  it("loads and sends nothing when the page names no recorder", () => {
    const doc = page({});
    const identify = vi.fn();
    window.kimmi = { identify, stop: vi.fn() };

    recordSession(ada, doc);

    expect(doc.querySelectorAll("script")).toHaveLength(0);
    expect(identify).not.toHaveBeenCalled();
  });

  it("loads the recorder once, with its project's key", () => {
    const doc = page(named);

    recordSession(ada, doc);
    recordSession(ada, doc);

    const scripts = recorderScripts(doc);
    expect(scripts).toHaveLength(1);
    expect(scripts[0].src).toBe("https://sessions.example.com/kimmi.js");
    expect(scripts[0].dataset.key).toBe("km_pub_0123abcd");
    expect(scripts[0].dataset.host).toBe("https://sessions.example.com");
  });

  it("names the member and their workspace once the recorder loads", () => {
    const doc = page(named);
    const identify = vi.fn();

    recordSession(ada, doc);
    window.kimmi = { identify, stop: vi.fn() };
    recorderScripts(doc)[0].dispatchEvent(new Event("load"));

    expect(identify).toHaveBeenCalledExactlyOnceWith("ws_1:usr_42", adaTraits);
  });

  it("names the member at once when the recorder already runs", () => {
    const identify = vi.fn();
    window.kimmi = { identify, stop: vi.fn() };

    recordSession(ada, page(named));

    expect(identify).toHaveBeenCalledExactlyOnceWith("ws_1:usr_42", adaTraits);
  });

  it("never sends the member's name or email", () => {
    const identify = vi.fn();
    window.kimmi = { identify, stop: vi.fn() };

    recordSession(ada, page(named));

    const sent = JSON.stringify(identify.mock.calls);
    expect(sent).not.toContain("ada@example.com");
    expect(sent).not.toContain("Ada Lovelace");
    expect(identify.mock.calls[0][1]).not.toHaveProperty("email");
    expect(identify.mock.calls[0][1]).not.toHaveProperty("name");
  });

  it("names no one without a workspace", () => {
    const identify = vi.fn();
    window.kimmi = { identify, stop: vi.fn() };

    recordSession({ ...ada, workspace: { id: "", name: "" } }, page(named));

    expect(identify).not.toHaveBeenCalled();
  });

  it("names the member again when their workspace changes or is renamed, and only then", () => {
    const doc = page(named);
    const identify = vi.fn();
    window.kimmi = { identify, stop: vi.fn() };

    recordSession(ada, doc);
    recordSession(ada, doc);
    const renamed = { ...ada, name: "Ada King" };
    recordSession(renamed, doc);
    recordSession({ ...ada, workspace: { id: "ws_1", name: "Acme Inc" } }, doc);
    recordSession({ ...ada, workspace: { id: "ws_2", name: "Globex" } }, doc);

    expect(identify.mock.calls).toEqual([
      ["ws_1:usr_42", adaTraits],
      ["ws_1:usr_42", { ...adaTraits, workspaceName: "Acme Inc" }],
      ["ws_2:usr_42", { ...adaTraits, workspaceId: "ws_2", workspaceName: "Globex" }],
    ]);
  });

  it("stops a recorder that finishes loading after the member signed out", () => {
    const doc = page(named);
    const kimmi = { identify: vi.fn(), stop: vi.fn() };

    recordSession(ada, doc);
    stopRecording();
    window.kimmi = kimmi;
    recorderScripts(doc)[0].dispatchEvent(new Event("load"));

    expect(kimmi.identify).not.toHaveBeenCalled();
    expect(kimmi.stop).toHaveBeenCalled();
  });
});

describe("trackSession", () => {
  it("does nothing when the page names no recorder", () => {
    const track = vi.fn();
    trackSession("reply_sent", undefined, window, page({}));

    window.kimmi = { identify: vi.fn(), track, stop: vi.fn() };
    recordSession(ada, page(named));

    expect(track).not.toHaveBeenCalled();
  });

  it("keeps what happens before the recorder knows the member, and tells it after naming them", () => {
    const doc = page(named);
    const calls: string[] = [];
    trackSession("workspace_created", undefined, window, doc);
    window.kimmi = {
      identify: () => calls.push("identify"),
      track: (name) => calls.push(name),
      stop: vi.fn(),
    };

    recordSession(ada, doc);
    trackSession("reply_sent", undefined, window, doc);

    expect(calls).toEqual(["identify", "workspace_created", "reply_sent"]);
  });

  it("forgets what waited when the member signs out", () => {
    const doc = page(named);
    const track = vi.fn();
    trackSession("reply_sent", undefined, window, doc);
    stopRecording();

    window.kimmi = { identify: vi.fn(), track, stop: vi.fn() };
    recordSession(ada, doc);

    expect(track).not.toHaveBeenCalled();
  });

  it("tells a sign-up once, with where it came from", () => {
    const doc = page(named);
    const track = vi.fn();
    window.kimmi = { identify: vi.fn(), track, stop: vi.fn() };
    const elsewhere = page({});
    Object.defineProperty(elsewhere, "referrer", { value: "https://www.example.org/a/private/page?q=1" });
    rememberOrigin(elsewhere);

    recordSession(ada, doc);
    recordSession({ ...ada, workspace: { id: "ws_2", name: "Globex" } }, doc);

    expect(track).toHaveBeenCalledExactlyOnceWith(
      "signed_up",
      expect.objectContaining({ source: "example.org", landing: window.location.pathname }),
    );
  });
});

describe("stopRecording", () => {
  it("stops the recorder, and does nothing without one", () => {
    expect(() => stopRecording()).not.toThrow();

    const stop = vi.fn();
    window.kimmi = { identify: vi.fn(), stop };
    stopRecording();

    expect(stop).toHaveBeenCalledOnce();
  });
});
