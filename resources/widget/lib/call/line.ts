/*
 * One side of a call, from the browser: the microphone, the socket to the
 * server, the agent's voice, and the direct line to a teammate. The visitor
 * and the teammate use the same class. Whoever draws the call hears about
 * every change through update, and reads level to move with the voices.
 */
import { Peer, type Signal } from "./peer";
import { ring } from "./ringing";
import { Speaker } from "./speaker";

/*
 * Ticket is the server's answer to starting or picking up a call: where to
 * connect, and a token good for one connection.
 */
export interface Ticket {
  id: string;
  conversation_id: string | null;
  url: string;
  protocol: string;
  token: string;
}

export type LineState = "connecting" | "agent" | "ringing" | "teammate" | "ended";

/*
 * LineUpdate is where the call stands. reason says why it ended: how the
 * server put it, "blocked" when the microphone was refused, or the code of
 * a refused start.
 */
export interface LineUpdate {
  state: LineState;
  reason?: string;
  teammate?: string;
}

export interface LineOptions {
  ticket: () => Promise<Ticket>;
  /* offers is true for the visitor, whose browser starts the direct line. */
  offers: boolean;
  update: (update: LineUpdate) => void;
  conversation?: (id: string) => void;
}

interface Said {
  type: string;
  state?: LineState;
  reason?: string;
  conversation_id?: string;
  teammate?: { name: string };
  ice_servers?: RTCIceServer[];
  data?: Signal;
}

export class Line {
  readonly #options: LineOptions;
  #context: AudioContext | undefined;
  #microphone: MediaStream | undefined;
  #socket: WebSocket | undefined;
  #speaker: Speaker | undefined;
  #peer: Peer | undefined;
  #heard: AnalyserNode | undefined;
  #spoken: AnalyserNode | undefined;
  #remote: HTMLAudioElement | undefined;
  #state: LineState = "connecting";
  #muted = false;
  #stopRinging: (() => void) | undefined;
  #closing: ReturnType<typeof setInterval> | undefined;

  constructor(options: LineOptions) {
    this.#options = options;
  }

  get state(): LineState {
    return this.#state;
  }

  get muted(): boolean {
    return this.#muted;
  }

  /*
   * mute silences the microphone, or opens it again. The call goes on.
   */
  mute(muted: boolean): void {
    this.#muted = muted;
    for (const track of this.#microphone?.getAudioTracks() ?? []) {
      track.enabled = !muted;
    }
  }

  /*
   * start opens the microphone and the call. Call it from a click, or the
   * browser keeps the sound off.
   */
  async start(): Promise<void> {
    this.#context = new AudioContext();
    void this.#context.resume();
    try {
      this.#microphone = await navigator.mediaDevices.getUserMedia({
        audio: { echoCancellation: true, noiseSuppression: true, autoGainControl: true },
      });
    } catch {
      this.#end("blocked");
      return;
    }
    try {
      const [ticket] = await Promise.all([this.#options.ticket(), this.#listen()]);
      if (!this.#over) {
        this.#connect(ticket);
      }
    } catch (error) {
      this.#end((error as { code?: string }).code ?? "failed");
    }
  }

  /*
   * hangUp ends the call from this side.
   */
  hangUp(): void {
    this.#say({ type: "hangup" });
    this.#end(this.#options.offers ? "visitor" : "teammate");
  }

  /*
   * level is how loud each side is right now, from 0 to 1.
   */
  level(): { me: number; them: number } {
    return { me: this.#muted ? 0 : loudness(this.#spoken), them: loudness(this.#heard) };
  }

  get #over(): boolean {
    return this.#state === "ended";
  }

  /*
   * listen gets the microphone's sound ready to send, and somewhere for the
   * other side's sound to come out.
   */
  async #listen(): Promise<void> {
    const [context, microphone] = [this.#context, this.#microphone];
    if (!context || !microphone) {
      return;
    }
    // A file of its own, because the sound thread loads it by its address.
    const { address, processor, rate } = await import("./capture");
    await context.audioWorklet.addModule(address);
    if (this.#over) {
      return;
    }
    const source = context.createMediaStreamSource(microphone);
    const capture = new AudioWorkletNode(context, processor, { numberOfOutputs: 1 });
    capture.port.onmessage = ({ data }) => {
      if (this.#socket?.readyState === WebSocket.OPEN) {
        this.#socket.send(data as ArrayBuffer);
      }
    };
    this.#spoken = context.createAnalyser();
    this.#heard = context.createAnalyser();
    source.connect(this.#spoken);
    // Its output is silence. Without a way out some browsers never run it.
    source.connect(capture).connect(context.destination);
    this.#heard.connect(context.destination);
    this.#speaker = new Speaker(context, this.#heard, rate);
  }

  #connect(ticket: Ticket): void {
    const socket = new WebSocket(ticket.url, [ticket.protocol, ticket.token]);
    socket.binaryType = "arraybuffer";
    socket.onmessage = ({ data }) => {
      if (typeof data !== "string") {
        this.#speaker?.play(data as ArrayBuffer);
        return;
      }
      this.#told(JSON.parse(data) as Said);
    };
    socket.onclose = () => this.#end("lost");
    // A socket the page's security policy refuses fails without ever closing.
    socket.onerror = () => this.#end("lost");
    this.#socket = socket;
  }

  #told(said: Said): void {
    if (said.type === "state" && said.state) {
      this.#move(said);
    } else if (said.type === "interrupted") {
      this.#speaker?.drop();
    } else if (said.type === "conversation" && said.conversation_id) {
      this.#options.conversation?.(said.conversation_id);
    } else if (said.type === "closing") {
      this.#finish();
    } else if (said.type === "signal" && said.data) {
      this.#peer?.hear(said.data);
    }
  }

  #move(said: Said): void {
    if (said.state === "ended") {
      this.#end(said.reason ?? "");
      return;
    }
    if (said.state === "teammate") {
      this.#meet(said.ice_servers ?? []);
    }
    this.#state = said.state ?? this.#state;
    this.#stopRinging?.();
    this.#stopRinging = this.#state === "ringing" && this.#context ? ring(this.#context, 0.04) : undefined;
    this.#options.update({ state: this.#state, teammate: said.teammate?.name });
  }

  /*
   * meet opens the direct line once a teammate is on the call.
   */
  #meet(servers: RTCIceServer[]): void {
    const [context, microphone, heard] = [this.#context, this.#microphone, this.#heard];
    if (!context || !microphone || !heard || this.#peer) {
      return;
    }
    this.#speaker?.drop();
    this.#peer = new Peer({
      servers,
      microphone,
      offers: this.#options.offers,
      send: (data) => this.#say({ type: "signal", data }),
      sound: (stream) => {
        // The element plays the sound; the copy only feeds the level.
        this.#remote = Object.assign(new Audio(), { srcObject: stream });
        void this.#remote.play().catch(() => undefined);
        const meter = context.createAnalyser();
        context.createMediaStreamSource(stream).connect(meter);
        this.#heard = meter;
      },
    });
  }

  /*
   * finish lets the agent's last words play out, then says goodbye.
   */
  #finish(): void {
    this.#closing ??= setInterval(() => {
      if (!this.#speaker?.busy) {
        clearInterval(this.#closing);
        this.#say({ type: "hangup" });
      }
    }, 100);
  }

  #say(message: { type: string; data?: Signal }): void {
    if (this.#socket?.readyState === WebSocket.OPEN) {
      this.#socket.send(JSON.stringify(message));
    }
  }

  /*
   * end lets go of the microphone and everything else, once.
   */
  #end(reason: string): void {
    if (this.#over) {
      return;
    }
    this.#state = "ended";
    clearInterval(this.#closing);
    this.#stopRinging?.();
    for (const track of this.#microphone?.getTracks() ?? []) {
      track.stop();
    }
    this.#speaker?.drop();
    this.#peer?.close();
    this.#remote?.pause();
    this.#socket?.close();
    void this.#context?.close().catch(() => undefined);
    this.#options.update({ state: "ended", reason });
  }
}

/*
 * loudness reads how loud a sound is right now, from 0 to 1.
 */
function loudness(analyser: AnalyserNode | undefined): number {
  if (!analyser) {
    return 0;
  }
  const samples = new Float32Array(512);
  analyser.getFloatTimeDomainData(samples);
  let sum = 0;
  for (const sample of samples) {
    sum += sample * sample;
  }

  return Math.min(1, Math.sqrt(sum / samples.length) * 5);
}
