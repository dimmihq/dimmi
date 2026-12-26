/*
 * One side of a call, from the browser: the microphone, the socket to the
 * server, the agent's voice, and the direct line to a teammate. The visitor
 * and the teammate use the same class. Whoever draws the call hears about
 * every change through update, and reads level to move with the voices.
 */

import { hold } from "./hold";
import { Peer, type Signal } from "./peer";
import { chime, ring } from "./ringing";
import { Speaker } from "./speaker";
import { Announcer, type Standing } from "./spoken";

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

export type LineState = "connecting" | "agent" | "waiting" | "ringing" | "teammate" | "ended";

/*
 * LineUpdate is where the call stands. reason says why it ended: how the
 * server put it, "blocked" when the microphone was refused, or the code of
 * a refused start. place and wait, in minutes, say how a waiting visitor
 * stands in the queue.
 */
export interface LineUpdate {
  state: LineState;
  reason?: string;
  teammate?: string;
  place?: number;
  wait?: Wait;
}

export interface Wait {
  min: number;
  max: number;
}

export interface LineOptions {
  ticket: () => Promise<Ticket>;
  /*
   * again asks for a way back to the call after its connection broke in the
   * queue. Without it such a call is lost.
   */
  again?: (call: string) => Promise<Ticket>;
  /* lines is the address of the recordings a waiting visitor hears. */
  lines?: string;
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
  place?: number;
  wait?: Wait;
  /* voice says the visitor's place out loud, where there are lines for it. */
  voice?: string;
  ice_servers?: RTCIceServer[];
  data?: Signal;
}

/*
 * The way back to the queue is tried every backEvery milliseconds, for as
 * long as the server keeps the place: backFor.
 */
const backEvery = 3000;
const backFor = 55_000;

/*
 * hush is how long, in milliseconds, the agent has to start saying that
 * the visitor has to wait before the music plays.
 */
const hush = 3000;

/*
 * musicVolume is how loud the music plays, from 0 to 1.
 */
const musicVolume = 0.5;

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
  #quiet = false;
  #stopRinging: (() => void) | undefined;
  #stopMusic: (() => void) | undefined;
  #under: GainNode | undefined;
  #announcer: Announcer | undefined;
  #stood: Standing = {};
  #music: ReturnType<typeof setInterval> | undefined;
  #call = "";
  #lostAt: number | undefined;
  #returning: ReturnType<typeof setTimeout> | undefined;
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
   * quiet turns the music of a wait off, or on again. The visitor still
   * hears their place.
   */
  quiet(quiet: boolean): void {
    this.#quiet = quiet;
    this.#stopMusic?.();
    this.#stopMusic = undefined;
    if (!quiet && this.#context && this.#under) {
      this.#stopMusic = hold(this.#context, this.#under, musicVolume);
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
   * unheard is true while nobody listens to the visitor: they wait for a
   * teammate, or ring one after a wait. The agent still listens while a
   * phone rings right away.
   */
  get #unheard(): boolean {
    return this.#state === "waiting" || (this.#state === "ringing" && this.#music !== undefined);
  }

  /*
   * queued is true while the visitor waits for a teammate, or rings one.
   */
  get #queued(): boolean {
    return this.#state === "waiting" || this.#state === "ringing";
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
      if (!this.#unheard && this.#socket?.readyState === WebSocket.OPEN) {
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
    this.#call = ticket.id;
    const socket = new WebSocket(ticket.url, [ticket.protocol, ticket.token]);
    socket.binaryType = "arraybuffer";
    socket.onmessage = ({ data }) => {
      if (typeof data !== "string") {
        this.#speaker?.play(data as ArrayBuffer);
        return;
      }
      this.#told(JSON.parse(data) as Said);
    };
    socket.onclose = () => this.#lose(socket);
    // A socket the page's security policy refuses fails without ever closing.
    socket.onerror = () => this.#lose(socket);
    this.#socket = socket;
  }

  /*
   * lose goes back to the visitor's place in the queue after the connection
   * broke, or ends a call that can't be gone back to.
   */
  #lose(socket: WebSocket): void {
    if (this.#over || socket !== this.#socket) {
      return;
    }
    if (!this.#options.again || !(this.#queued || this.#lostAt)) {
      this.#end("lost");
      return;
    }
    this.#socket = undefined;
    this.#lostAt ??= performance.now();
    this.#options.update({ state: "connecting" });
    this.#return();
  }

  #return(): void {
    this.#returning = setTimeout(async () => {
      try {
        const ticket = await this.#options.again?.(this.#call);
        if (ticket && !this.#over) {
          this.#connect(ticket);
        }
      } catch (error) {
        const refused = (error as { code?: string }).code === "call_over";
        if (refused || performance.now() - (this.#lostAt ?? 0) > backFor) {
          this.#end("lost");
        } else if (!this.#over) {
          this.#return();
        }
      }
    }, backEvery);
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
    const before = this.#state;
    this.#state = said.state ?? this.#state;
    this.#lostAt = undefined;
    if (this.#state === "waiting") {
      this.#stood = { voice: said.voice, place: said.place, minutes: said.wait?.min };
      this.#announcer?.stands(this.#stood);
    }
    if (this.#state !== before) {
      this.#sound();
    }
    this.#options.update({
      state: this.#state,
      teammate: said.teammate?.name,
      place: said.place,
      wait: said.wait,
    });
  }

  /*
   * sound plays what goes with the state: music from the first wait until
   * somebody joins, or a phone ringing for a visitor who never waited.
   */
  #sound(): void {
    this.#stopRinging?.();
    this.#stopRinging = undefined;
    const context = this.#context;
    if (!context) {
      return;
    }
    if (this.#state === "waiting") {
      this.#playMusic(context);
    } else if (this.#state === "ringing" && !this.#music) {
      this.#stopRinging = ring(context, 0.04);
    } else if (this.#state !== "ringing" && this.#music) {
      this.#endMusic();
      if (this.#state === "teammate") {
        chime(context, 0.06);
      }
    }
  }

  /*
   * playMusic starts the music once the agent finished telling the visitor
   * that they have to wait.
   */
  #playMusic(context: AudioContext): void {
    const since = performance.now();
    this.#music ??= setInterval(() => {
      if (performance.now() - since >= hush && !this.#speaker?.busy) {
        clearInterval(this.#music);
        this.#under = context.createGain();
        this.#under.connect(context.destination);
        if (this.#options.lines) {
          this.#announcer = new Announcer(context, this.#options.lines, this.#under, this.#stood);
        }
        this.quiet(this.#quiet);
      }
    }, 250);
  }

  #endMusic(): void {
    clearInterval(this.#music);
    this.#music = undefined;
    this.#announcer?.stop();
    this.#announcer = undefined;
    this.#under = undefined;
    this.#stopMusic?.();
    this.#stopMusic = undefined;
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
    clearTimeout(this.#returning);
    this.#stopRinging?.();
    this.#endMusic();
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
