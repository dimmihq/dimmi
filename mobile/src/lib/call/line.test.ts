import { beforeEach, describe, expect, it, vi } from "vitest";

import { Line, type LineUpdate } from "./line";
import * as sound from "./sound";

vi.mock("./sound", () => ({ openMicrophone: vi.fn(), connectionTo: vi.fn(), hear: vi.fn(), letGo: vi.fn() }));

const ticket = { id: "1", url: "wss://dimmi.test/call", protocol: "dimmi", token: "once" };
const offer = { type: "signal", data: { description: { type: "offer", sdp: "theirs" } } };

class FakeSocket {
  static OPEN = 1;
  static last: FakeSocket;
  readyState = 1;
  sent: unknown[] = [];
  onopen?: () => void;
  onclose?: () => void;
  onmessage?: (event: { data: string }) => void;

  constructor(
    readonly url: string,
    readonly protocols: string[],
  ) {
    FakeSocket.last = this;
  }

  send(data: unknown) {
    this.sent.push(typeof data === "string" ? JSON.parse(data) : data);
  }

  close() {
    this.readyState = 3;
    this.onclose?.();
  }

  tell(message: object) {
    this.onmessage?.({ data: JSON.stringify(message) });
  }
}

class FakeConnection {
  connectionState = "new";
  remoteDescription: unknown = null;
  localDescription: unknown = null;
  candidates: unknown[] = [];
  closed = false;
  heard: Record<string, (event: unknown) => void> = {};
  addTrack = vi.fn();
  addEventListener(name: string, listener: (event: unknown) => void) {
    this.heard[name] = listener;
  }
  async setRemoteDescription(description: unknown) {
    this.remoteDescription = description;
  }
  async createAnswer() {
    return { type: "answer", sdp: "ours" };
  }
  async setLocalDescription(description: unknown) {
    this.localDescription = description;
  }
  async addIceCandidate(candidate: unknown) {
    this.candidates.push(candidate);
  }
  close() {
    this.closed = true;
  }
}

const settle = () => new Promise((resolve) => setTimeout(resolve, 0));

let connection: FakeConnection;
let track: { enabled: boolean; stop: () => void };
let speak: (frame: ArrayBuffer) => void;
let updates: LineUpdate[];
const stopHearing = vi.fn();

function line(answer: () => Promise<typeof ticket> = async () => ticket) {
  return new Line({ ticket: answer, update: (update) => updates.push(update) });
}

beforeEach(() => {
  vi.clearAllMocks();
  vi.stubGlobal("WebSocket", FakeSocket);
  connection = new FakeConnection();
  track = { enabled: true, stop: vi.fn() };
  updates = [];
  vi.mocked(sound.openMicrophone).mockResolvedValue({
    getTracks: () => [track],
    getAudioTracks: () => [track],
  } as never);
  vi.mocked(sound.connectionTo).mockResolvedValue(connection as never);
  vi.mocked(sound.letGo).mockResolvedValue();
  vi.mocked(sound.hear).mockImplementation(async (_, onFrame) => {
    speak = onFrame;
    return stopHearing;
  });
});

describe("Line", () => {
  it("answers the customer's offer and reports when they can talk", async () => {
    await line().start();
    const socket = FakeSocket.last;
    expect(socket.protocols).toEqual(["dimmi", "once"]);

    socket.tell({ type: "state", state: "teammate", ice_servers: [{ urls: "turn:relay.test" }] });
    socket.tell({ type: "signal", data: { candidate: { candidate: "early" } } });
    socket.tell(offer);
    await settle();

    expect(sound.connectionTo).toHaveBeenCalledWith([{ urls: "turn:relay.test" }]);
    expect(connection.candidates).toEqual([{ candidate: "early" }]);
    expect(socket.sent).toEqual([{ type: "signal", data: { description: { type: "answer", sdp: "ours" } } }]);

    connection.connectionState = "connected";
    connection.heard.connectionstatechange?.({});
    expect(updates).toEqual([{ state: "talking" }]);
  });

  it("sends silence for the transcript while muted", async () => {
    const call = line();
    await call.start();
    FakeSocket.last.tell({ type: "state", state: "teammate" });
    await settle();

    speak(new Uint8Array([1, 2]).buffer);
    call.mute(true);
    speak(new Uint8Array([3, 4]).buffer);

    expect(track.enabled).toBe(false);
    expect(FakeSocket.last.sent.map((frame) => [...new Uint8Array(frame as ArrayBuffer)])).toEqual([
      [1, 2],
      [0, 0],
    ]);
  });

  it("lets go of everything once when they hang up", async () => {
    const call = line();
    await call.start();
    FakeSocket.last.tell({ type: "state", state: "teammate" });
    await settle();
    call.hangUp();
    await settle();

    expect(FakeSocket.last.sent).toEqual([{ type: "hangup" }]);
    expect(connection.closed).toBe(true);
    expect(stopHearing).toHaveBeenCalledOnce();
    expect(sound.letGo).toHaveBeenCalledOnce();
    expect(updates).toEqual([{ state: "ended", reason: "teammate" }]);
  });

  it("doesn't take the call when the microphone is refused", async () => {
    vi.mocked(sound.openMicrophone).mockRejectedValue(new Error("no"));
    const answer = vi.fn(async () => ticket);
    await line(answer).start();

    expect(answer).not.toHaveBeenCalled();
    expect(updates).toEqual([{ state: "ended", reason: "blocked" }]);
  });

  it("gives up on a microphone that never opens, and lets go of one that opens late", async () => {
    vi.useFakeTimers();
    let open: (microphone: never) => void = () => undefined;
    vi.mocked(sound.openMicrophone).mockReturnValue(new Promise((resolve) => (open = resolve)));
    const answer = vi.fn(async () => ticket);
    const starting = line(answer).start();
    vi.advanceTimersByTime(15_000);
    vi.useRealTimers();
    expect(updates).toEqual([{ state: "ended", reason: "blocked" }]);

    open({ getTracks: () => [track] } as never);
    await starting;
    expect(answer).not.toHaveBeenCalled();
    expect(sound.letGo).toHaveBeenCalledOnce();
  });

  it("gives up when the two never get connected, and tells the customer", async () => {
    vi.useFakeTimers();
    await line().start();
    vi.advanceTimersByTime(25_000);
    vi.useRealTimers();

    expect(FakeSocket.last.sent).toEqual([{ type: "hangup" }]);
    expect(updates).toEqual([{ state: "ended", reason: "failed" }]);
  });

  it("says why an answer was refused, and when the connection drops", async () => {
    await line(() => Promise.reject(Object.assign(new Error("late"), { code: "call_taken" }))).start();
    await line().start();
    FakeSocket.last.close();

    expect(updates.map((update) => update.reason)).toEqual(["call_taken", "lost"]);
  });

  it("tells the customer when they hang up while the call is being answered", async () => {
    let give: (value: typeof ticket) => void = () => undefined;
    const call = line(() => new Promise((resolve) => (give = resolve)));
    const starting = call.start();
    await settle();
    call.hangUp();
    give(ticket);
    await starting;
    FakeSocket.last.onopen?.();

    expect(FakeSocket.last.sent).toEqual([{ type: "hangup" }]);
    expect(updates).toHaveLength(1);
  });
});
