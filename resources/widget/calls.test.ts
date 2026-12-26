import "./lib/thread_parts";
import "./lib/call_parts";
import "./lib/call/capture";
import { boot } from "./core";
import type { DimmiWindow } from "./settings";

const music = vi.hoisted(() => ({ hold: vi.fn(), stop: vi.fn() }));
vi.mock("./lib/call/hold", () => ({ hold: music.hold.mockReturnValue(music.stop) }));

const win = window as Window & DimmiWindow;
const api = "https://app.example.com/widget/v1";

const session = { id: "wss_1", token: "dmi_ws_1", kind: "anonymous", contact: { id: "ctc_1" } };
const ticket = {
  id: "vcl_1",
  conversation_id: null,
  url: "wss://app.example.com/connection/call",
  protocol: "dimmi.call.v1",
  token: "tok_1",
};

const said = (id: string, type: string, body: string, minute: number) => ({
  id,
  conversation_id: "conv_1",
  author: { type, name: null, avatar_url: null },
  body,
  attachments: [],
  created_at: `2026-01-01T10:0${minute}:00Z`,
});

const happened = (name: string, minute: number, more = {}) => ({
  id: `msg_${name}`,
  name,
  teammate: null,
  duration_seconds: null,
  missed: false,
  created_at: `2026-01-01T10:0${minute}:30Z`,
  ...more,
});

function serve(
  calls: boolean,
  start: () => { status: number; body: unknown },
  chat: { messages: unknown[]; calls: unknown[] } = { messages: [], calls: [] },
) {
  const asked: { path: string; body: unknown }[] = [];
  const answers: Record<string, () => { status: number; body: unknown }> = {
    "/apps/wgt_1/config": () => ({
      status: 200,
      body: { data: { company: { name: "Shop" }, tabs: ["home", "messages"], features: { calls } } },
    }),
    "/apps/wgt_1/availability": () => ({ status: 200, body: { data: { online: true, team: [] } } }),
    "/sessions": () => ({ status: 201, body: { data: session } }),
    "/calls": start,
    "/conversations": () => ({ status: 200, body: { data: [] } }),
    "/conversations/conv_1/messages": () => ({ status: 200, body: { data: chat.messages } }),
    "/conversations/conv_1/call-events": () => ({ status: 200, body: { data: chat.calls } }),
  };
  const fetch = async (url: string | URL | Request, init: RequestInit = {}) => {
    const path = String(url).replace(api, "").split("?")[0] ?? "";
    asked.push({ path, body: init.body ? JSON.parse(String(init.body)) : undefined });
    const answer = answers[path]?.() ?? { status: 404, body: { code: "not_found" } };
    return new Response(JSON.stringify(answer.body), { status: answer.status });
  };
  vi.stubGlobal("fetch", vi.fn(fetch));

  return asked;
}

/*
 * FakeSocket stands in for the call's connection.
 */
class FakeSocket {
  static OPEN = 1;
  static last: FakeSocket | undefined;
  readyState = 1;
  binaryType = "";
  onmessage: ((event: { data: unknown }) => void) | null = null;
  onclose: (() => void) | null = null;
  onerror: (() => void) | null = null;
  readonly said: unknown[] = [];

  constructor(
    readonly url: string,
    readonly protocols: string[],
  ) {
    FakeSocket.last = this;
  }

  send(data: unknown) {
    this.said.push(data);
  }

  close() {
    this.readyState = 3;
  }

  tell(message: object) {
    this.onmessage?.({ data: JSON.stringify(message) });
  }
}

const noop = () => undefined;
const node = () => ({ connect: (next: unknown) => next, getFloatTimeDomainData: () => undefined });

class FakeContext {
  currentTime = 0;
  destination = {};
  audioWorklet = { addModule: async () => undefined };
  resume = async () => undefined;
  close = async () => undefined;
  createMediaStreamSource = node;
  createAnalyser = node;
  createGain = () => ({
    ...node(),
    gain: { setValueAtTime: noop, linearRampToValueAtTime: noop, setTargetAtTime: noop },
  });
  createOscillator = () => ({ ...node(), frequency: {}, start: noop, stop: noop });
  decodeAudioData = async () => ({});
  createBufferSource = () => {
    const source = { ...node(), onended: undefined as (() => void) | undefined, stop: () => undefined };

    return Object.assign(source, { start: () => setTimeout(() => source.onended?.(), 2000) });
  };
}

const sound: { onmessage?: (event: { data: ArrayBuffer }) => void } = {};
const track = { enabled: true, stopped: false, stop: () => Object.assign(track, { stopped: true }) };
const microphone = { getAudioTracks: () => [track], getTracks: () => [track] };

const settle = async () => {
  for (let i = 0; i < 12; i++) {
    await new Promise((resolve) => setTimeout(resolve, 0));
  }
};
const shadow = () => document.getElementById("dimmi-messenger")?.shadowRoot as ShadowRoot;
const dock = () => shadow().querySelector<HTMLElement>(".call");
const press = (selector: string) => shadow().querySelector<HTMLElement>(selector)?.click();

function allow(getUserMedia: () => Promise<unknown>) {
  vi.stubGlobal("isSecureContext", true);
  vi.stubGlobal("AudioContext", FakeContext);
  vi.stubGlobal(
    "AudioWorkletNode",
    class {
      port = sound;
      connect = () => undefined;
    },
  );
  vi.stubGlobal("WebSocket", FakeSocket);
  Object.defineProperty(navigator, "mediaDevices", { value: { getUserMedia }, configurable: true });
}

async function open() {
  boot(win, document);
  await settle();
  win.Dimmi?.("open");
}

const intervals: ReturnType<typeof setInterval>[] = [];
const startInterval = window.setInterval.bind(window);

beforeEach(() => {
  vi.spyOn(window, "setInterval").mockImplementation((handler: TimerHandler, ms?: number) => {
    const handle = startInterval(handler, ms);
    intervals.push(handle);
    return handle;
  });
  delete win.Dimmi;
  win.__dimmi = { appId: "wgt_1", apiBase: "https://app.example.com" };
  document.body.innerHTML = "";
  localStorage.clear();
  FakeSocket.last = undefined;
  Object.assign(track, { enabled: true, stopped: false });
  vi.stubGlobal("EventSource", class {});
  allow(async () => microphone);
});

afterEach(() => {
  press('[data-line="end"]');
  press('[data-line="dismiss"]');
  for (const handle of intervals.splice(0)) {
    clearInterval(handle);
  }
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe("a voice call", () => {
  it("is offered only where the workspace turned calls on and the page may hold one", async () => {
    serve(false, () => ({ status: 503, body: {} }));
    await open();
    expect(shadow().querySelector('[data-action="click->call"]')).toBeNull();

    document.body.innerHTML = "";
    serve(true, () => ({ status: 503, body: {} }));
    vi.stubGlobal("isSecureContext", false);
    await open();
    expect(shadow().querySelector('[data-action="click->call"]')).toBeNull();
  });

  it("runs from the button to hanging up", async () => {
    const asked = serve(true, () => ({ status: 201, body: { data: ticket } }));
    await open();
    press('.view[data-view="home"] [data-action="click->call"]');
    await settle();

    expect(dock()?.dataset.state).toBe("connecting");
    expect(asked.find(({ path }) => path === "/calls")?.body).toEqual({});
    const socket = FakeSocket.last;
    expect([socket?.url, socket?.protocols]).toEqual([ticket.url, ["dimmi.call.v1", "tok_1"]]);

    socket?.tell({ type: "state", state: "agent" });
    expect(dock()?.textContent).toContain("AI agent");
    socket?.tell({ type: "conversation", conversation_id: "conv_1" });
    await settle();
    expect(asked.map(({ path }) => path)).toContain("/conversations/conv_1/messages");

    press('[data-line="mute"]');
    expect(track.enabled).toBe(false);
    expect(dock()?.querySelector('[data-line="mute"]')?.getAttribute("aria-label")).toBe("Unmute");

    press('[data-line="end"]');
    expect(socket?.said).toContain('{"type":"hangup"}');
    expect(track.stopped).toBe(true);
    expect(dock()?.dataset.state).toBe("ended");
    press('[data-line="dismiss"]');
    expect(dock()).toBeNull();
  });

  it("leaves lines in the chat where it started, was joined and ended", async () => {
    const chat = {
      messages: [said("msg_1", "contact", "Get me a person", 1), said("msg_2", "contact", "Thanks, bye", 3)],
      calls: [
        happened("call.started", 0),
        happened("call.answered", 2, { teammate: { name: "Maya" } }),
        happened("call.ended", 4, { duration_seconds: 245 }),
      ],
    };
    serve(true, () => ({ status: 201, body: { data: ticket } }), chat);
    await open();
    press('[data-action="click->call"]');
    await settle();
    FakeSocket.last?.tell({ type: "conversation", conversation_id: "conv_1" });
    await settle();

    const thread = [...shadow().querySelectorAll(".thread .call-line, .thread .bubble")].map((e) => e.textContent);
    expect(thread[0]).toMatch(/^Call started · /);
    expect(thread.slice(1)).toEqual(["Get me a person", "Maya joined the call", "Thanks, bye", "Call ended · 4:05"]);
    expect(shadow().querySelector(".thread .delivery")).toBeNull();
  });

  it("says in the chat that nobody picked up", async () => {
    const missed = happened("call.ended", 4, { duration_seconds: 45, waited_seconds: 30, missed: true });
    serve(true, () => ({ status: 201, body: { data: ticket } }), { messages: [], calls: [missed] });
    await open();
    press('[data-action="click->call"]');
    await settle();
    FakeSocket.last?.tell({ type: "conversation", conversation_id: "conv_1" });
    await settle();

    expect(shadow().querySelector(".call-line")?.textContent).toBe(
      "Call ended · 0:45 · Waited 0:30 · Nobody picked up",
    );
  });

  it("stays on when the messenger is drawn again", async () => {
    serve(true, () => ({ status: 201, body: { data: ticket } }));
    await open();
    press('[data-action="click->call"]');
    await settle();
    FakeSocket.last?.tell({ type: "state", state: "agent" });
    win.Dimmi?.("update", { appearance: { primary_color: "#ff0000" } });
    await settle();

    expect(dock()?.dataset.state).toBe("agent");
  });

  it("says why it could not start", async () => {
    serve(true, () => ({ status: 429, body: { code: "calls_busy", message: "Busy." } }));
    await open();
    press('[data-action="click->call"]');
    await settle();
    expect(dock()?.textContent).toContain("All lines are busy");
    press('[data-line="dismiss"]');

    allow(() => Promise.reject(new Error("no")));
    press('[data-action="click->call"]');
    await settle();
    expect(dock()?.textContent).toContain("Allow the microphone");
  });

  it("says the call dropped when the connection goes", async () => {
    serve(true, () => ({ status: 201, body: { data: ticket } }));
    await open();
    press('[data-action="click->call"]');
    await settle();
    FakeSocket.last?.tell({ type: "state", state: "agent" });
    FakeSocket.last?.onclose?.();

    expect(dock()?.textContent).toContain("The call dropped");
    expect(track.stopped).toBe(true);
  });

  it("shows a waiting visitor their place and takes them back to it", async () => {
    vi.useFakeTimers({ toFake: ["setTimeout", "setInterval", "clearTimeout", "clearInterval", "performance"] });
    try {
      const pass = (ms: number) => vi.advanceTimersByTimeAsync(ms);
      const asked = serve(true, () => ({ status: 201, body: { data: ticket } }));
      boot(win, document);
      await pass(10);
      win.Dimmi?.("open");
      press('[data-action="click->call"]');
      await pass(10);
      const socket = FakeSocket.last;
      socket?.tell({ type: "state", state: "agent" });
      socket?.tell({ type: "state", state: "waiting", place: 23, wait: { min: 5, max: 10 } });
      expect(dock()?.textContent).toContain("You are number 23 in the queue");
      expect(dock()?.textContent).toContain("About 5 to 10 minutes");
      socket?.tell({ type: "state", state: "waiting", place: 1, wait: { min: 0, max: 5 } });
      expect(dock()?.textContent).toContain("You are next in the queue");
      expect(dock()?.textContent).toContain("Less than 5 minutes");

      await pass(3500);
      expect(music.hold).toHaveBeenCalledOnce();
      press('[data-line="music"]');
      expect(music.stop).toHaveBeenCalledOnce();
      press('[data-line="music"]');
      expect(music.hold).toHaveBeenCalledTimes(2);

      socket?.onclose?.();
      expect(dock()?.dataset.state).toBe("connecting");
      await pass(3100);
      expect(asked.filter(({ path }) => path === "/calls").at(-1)?.body).toEqual({ call_id: "vcl_1" });
      expect(FakeSocket.last).not.toBe(socket);
      FakeSocket.last?.tell({ type: "state", state: "waiting", place: 1 });
      expect(dock()?.textContent).toContain("Waiting for a teammate");

      expect(dock()?.querySelector('[data-line="chat"]')).toBeNull();
      // Moving only the clock saves drawing the call for every second of it.
      const later = performance.now() + 5 * 60_000;
      const clock = vi.spyOn(performance, "now").mockReturnValue(later);
      vi.advanceTimersByTime(1000);
      clock.mockRestore();
      press('[data-line="chat"]');
      expect(FakeSocket.last?.said).toContain('{"type":"hangup"}');
      expect(music.hold).toHaveBeenCalledTimes(2);
      expect(music.stop).toHaveBeenCalledTimes(2);
      expect(dock()?.textContent).toContain("The team has your question and will reply here.");
    } finally {
      vi.useRealTimers();
    }
  });

  it("says a waiting visitor's place out loud, where there are lines for it", async () => {
    vi.useFakeTimers({ toFake: ["setTimeout", "setInterval", "clearTimeout", "clearInterval", "performance"] });
    try {
      const pass = (ms: number) => vi.advanceTimersByTimeAsync(ms);
      const asked = serve(true, () => ({ status: 201, body: { data: ticket } }));
      const said = () =>
        asked.flatMap(({ path }) => /\/lines-\w+\/(.+)\.mp3$/.exec(path)?.[1] ?? []).splice(heard, Infinity);
      let heard = 0;
      const answer = globalThis.fetch;
      vi.stubGlobal("fetch", async (url: string, init?: RequestInit) => {
        const got = await answer(url, init);
        return String(url).endsWith(".mp3") ? new Response("sound") : got;
      });
      const stand = (more: object) => FakeSocket.last?.tell({ type: "state", state: "waiting", ...more });
      boot(win, document);
      await pass(10);
      win.Dimmi?.("open");
      press('[data-action="click->call"]');
      await pass(10);

      stand({ place: 3, wait: { min: 5, max: 10 }, voice: "en/warm" });
      await pass(2900);
      expect(said()).toEqual([]);
      await pass(2000);
      expect(said()).toEqual(["en/warm/place-3", "en/warm/wait-5"]);
      heard = 2;

      stand({ place: 2, voice: "en/warm" });
      stand({ place: 1, voice: "en/warm" });
      await pass(10_000);
      expect(said()).toEqual([]);
      await pass(20_000);
      expect(said()).toEqual(["en/warm/next"]);
      heard = 3;
      await pass(65_000);
      expect(said()).toEqual(["en/warm/stay"]);
      heard = 4;

      FakeSocket.last?.tell({ type: "state", state: "agent" });
      await pass(120_000);
      expect(said()).toEqual([]);
    } finally {
      vi.useRealTimers();
    }
  });

  it("sends what the visitor says while a phone rings, but not once they wait", async () => {
    serve(true, () => ({ status: 201, body: { data: ticket } }));
    await open();
    press('[data-action="click->call"]');
    await settle();
    const socket = FakeSocket.last;
    const heard = (state: string) => {
      const before = socket?.said.length ?? 0;
      socket?.tell({ type: "state", state });
      sound.onmessage?.({ data: new ArrayBuffer(2) });

      return (socket?.said.length ?? 0) > before;
    };
    expect(["agent", "ringing", "waiting", "ringing", "agent"].map(heard)).toEqual([true, true, false, false, true]);
  });

  it("only plays music to a visitor whose language has no lines", async () => {
    vi.useFakeTimers({ toFake: ["setTimeout", "setInterval", "clearTimeout", "clearInterval", "performance"] });
    try {
      const asked = serve(true, () => ({ status: 201, body: { data: ticket } }));
      boot(win, document);
      await vi.advanceTimersByTimeAsync(10);
      win.Dimmi?.("open");
      press('[data-action="click->call"]');
      await vi.advanceTimersByTimeAsync(10);
      FakeSocket.last?.tell({ type: "state", state: "waiting", place: 2 });
      await vi.advanceTimersByTimeAsync(90_000);
      expect(asked.filter(({ path }) => path.endsWith(".mp3"))).toEqual([]);
    } finally {
      vi.useRealTimers();
    }
  });

  it("ends when the page's security policy refuses the connection", async () => {
    serve(true, () => ({ status: 201, body: { data: ticket } }));
    await open();
    press('[data-action="click->call"]');
    await settle();
    expect(dock()?.dataset.state).toBe("connecting");
    FakeSocket.last?.onerror?.();

    expect(dock()?.dataset.state).toBe("ended");
    expect(dock()?.textContent).toContain("The call dropped");
    expect(track.stopped).toBe(true);
  });
});
