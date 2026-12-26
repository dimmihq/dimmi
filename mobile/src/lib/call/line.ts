/*
 * The teammate's side of a call. A socket to the server sets up the
 * direct line to the customer and carries the teammate's voice for the
 * transcript; the two voices travel on the direct line, through a relay.
 * The customer's browser offers and this side answers.
 */
import type { MediaStream } from "@livekit/react-native-webrtc";

import type { Ticket } from "../api/calls";
import { type Connection, connectionTo, hear, letGo, openMicrophone } from "./sound";

interface Signal {
  description?: { type: string; sdp: string };
  candidate?: RTCIceCandidateInit;
}

interface Said {
  type: string;
  state?: string;
  reason?: string;
  ice_servers?: RTCIceServer[];
  data?: Signal;
}

/*
 * LineUpdate is where the call stands. reason says why it ended: how the
 * server put it, "blocked" when the microphone was refused, "lost" when
 * the connection went away, or the code of a refused answer.
 */
export interface LineUpdate {
  state: "connecting" | "talking" | "ended";
  reason?: string;
}

export interface LineOptions {
  ticket: () => Promise<Ticket>;
  update: (update: LineUpdate) => void;
}

/*
 * microphoneWait is how long the microphone may take, in milliseconds. A
 * locked phone never shows its question about the microphone, and the
 * call rings on for the rest of the team until this side has answered.
 */
const microphoneWait = 15_000;

/*
 * connectWait is how long the two may take to hear each other once the
 * call is picked up, in milliseconds. The server gives a side that never
 * comes 15 seconds, and the relay needs a few more.
 */
const connectWait = 25_000;

export class Line {
  readonly #options: LineOptions;
  #microphone: MediaStream | undefined;
  #socket: WebSocket | undefined;
  #connection: Promise<Connection> | undefined;
  #stopHearing: (() => void) | undefined;
  #early: RTCIceCandidateInit[] = [];
  #work: Promise<void> = Promise.resolve();
  #muted = false;
  #over = false;
  #connecting: ReturnType<typeof setTimeout> | undefined;

  constructor(options: LineOptions) {
    this.#options = options;
  }

  async start(): Promise<void> {
    const opening = openMicrophone();
    const late = setTimeout(() => this.#end("blocked"), microphoneWait);
    try {
      this.#microphone = await opening;
    } catch {
      this.#end("blocked");
      return;
    } finally {
      clearTimeout(late);
    }
    if (this.#over) {
      void letGo(this.#microphone).catch(() => undefined);
      return;
    }
    this.#connecting = setTimeout(() => {
      this.#say({ type: "hangup" });
      this.#end("failed");
    }, connectWait);
    try {
      const ticket = await this.#options.ticket();
      this.#connect(ticket);
    } catch (error) {
      this.#end((error as { code?: string }).code ?? "failed");
    }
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

  hangUp(): void {
    this.#say({ type: "hangup" });
    this.#end("teammate");
  }

  #connect(ticket: Ticket): void {
    const socket = new WebSocket(ticket.url, [ticket.protocol, ticket.token]);
    socket.binaryType = "arraybuffer";
    socket.onmessage = ({ data }) => {
      if (typeof data === "string") {
        this.#told(JSON.parse(data) as Said);
      }
    };
    socket.onclose = () => this.#end("lost");
    this.#socket = socket;
    if (this.#over) {
      // They hung up while the call was being answered: the customer must hear so.
      socket.onopen = () => {
        this.#say({ type: "hangup" });
        socket.close();
      };
    }
  }

  #told(said: Said): void {
    if (said.type === "signal" && said.data) {
      const signal = said.data;
      this.#queue((connection) => this.#take(connection, signal));
    } else if (said.type === "state" && said.state === "ended") {
      this.#end(said.reason ?? "");
    } else if (said.type === "state" && said.state === "teammate") {
      this.#meet(said.ice_servers ?? []);
    }
  }

  /*
   * meet opens the direct line, and starts writing down what is said here.
   */
  #meet(servers: RTCIceServer[]): void {
    const microphone = this.#microphone;
    if (!microphone || this.#connection || this.#over) {
      return;
    }
    this.#connection = this.#open(servers, microphone);
    this.#connection.catch(() => this.#end("failed"));
    void this.#transcribe(microphone);
  }

  async #open(servers: RTCIceServer[], microphone: MediaStream): Promise<Connection> {
    const connection = await connectionTo(servers);
    for (const track of microphone.getAudioTracks()) {
      connection.addTrack(track, microphone);
    }
    connection.addEventListener("icecandidate", ({ candidate }) => {
      if (candidate) {
        this.#say({ type: "signal", data: { candidate: candidate.toJSON() as RTCIceCandidateInit } });
      }
    });
    connection.addEventListener("connectionstatechange", () => {
      if (connection.connectionState === "connected") {
        clearTimeout(this.#connecting);
        this.#options.update({ state: "talking" });
      }
    });

    return connection;
  }

  /*
   * transcribe sends the voice to the server. A call without it still
   * works; only this side's words are missing from the conversation.
   */
  async #transcribe(microphone: MediaStream): Promise<void> {
    const stop = await hear(microphone, (frame) => {
      if (this.#socket?.readyState === WebSocket.OPEN) {
        this.#socket.send(this.#muted ? new ArrayBuffer(frame.byteLength) : frame);
      }
    }).catch(() => undefined);
    if (this.#over) {
      stop?.();
    } else {
      this.#stopHearing = stop;
    }
  }

  /*
   * queue takes the customer's signals one at a time, in their order.
   */
  #queue(step: (connection: Connection) => Promise<void>): void {
    this.#work = this.#work
      .then(async () => {
        const connection = await this.#connection;
        if (connection && !this.#over) {
          await step(connection);
        }
      })
      .catch(() => undefined);
  }

  async #take(connection: Connection, { description, candidate }: Signal): Promise<void> {
    if (description) {
      await connection.setRemoteDescription(description);
      if (description.type === "offer") {
        const answer = await connection.createAnswer();
        await connection.setLocalDescription(answer);
        const local = connection.localDescription ?? answer;
        this.#say({ type: "signal", data: { description: { type: local.type ?? "answer", sdp: local.sdp ?? "" } } });
      }
      for (const early of this.#early.splice(0)) {
        await connection.addIceCandidate(early);
      }
    }
    if (candidate) {
      if (connection.remoteDescription) {
        await connection.addIceCandidate(candidate);
      } else {
        this.#early.push(candidate);
      }
    }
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
    this.#over = true;
    clearTimeout(this.#connecting);
    this.#stopHearing?.();
    this.#socket?.close();
    void this.#connection?.then((connection) => connection.close()).catch(() => undefined);
    if (this.#microphone) {
      void letGo(this.#microphone).catch(() => undefined);
    }
    this.#options.update({ state: "ended", reason });
  }
}
