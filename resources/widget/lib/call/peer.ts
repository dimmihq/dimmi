/*
 * The direct line between the visitor and a teammate. The two browsers
 * describe themselves to each other through the call's socket, then the
 * sound travels between them, through a relay so neither learns the other's
 * address. The visitor's side offers and the teammate's answers.
 */

/*
 * Signal is what one browser tells the other to get connected.
 */
export interface Signal {
  description?: RTCSessionDescriptionInit;
  candidate?: RTCIceCandidateInit;
}

export interface PeerOptions {
  servers: RTCIceServer[];
  microphone: MediaStream;
  offers: boolean;
  send: (signal: Signal) => void;
  sound: (stream: MediaStream) => void;
}

export class Peer {
  readonly #connection: RTCPeerConnection;
  readonly #options: PeerOptions;
  #early: RTCIceCandidateInit[] = [];
  #work: Promise<void> = Promise.resolve();

  constructor(options: PeerOptions) {
    this.#options = options;
    this.#connection = new RTCPeerConnection({
      iceServers: options.servers,
      iceTransportPolicy: options.servers.length > 0 ? "relay" : "all",
    });
    for (const track of options.microphone.getAudioTracks()) {
      this.#connection.addTrack(track, options.microphone);
    }
    this.#connection.ontrack = ({ streams, track }) => options.sound(streams[0] ?? new MediaStream([track]));
    this.#connection.onicecandidate = ({ candidate }) => {
      if (candidate) {
        options.send({ candidate: candidate.toJSON() });
      }
    };
    if (options.offers) {
      this.#connection.onnegotiationneeded = () => this.#queue(() => this.#offer());
      this.#connection.onconnectionstatechange = () => {
        if (this.#connection.connectionState === "failed") {
          this.#connection.restartIce();
        }
      };
    }
  }

  /*
   * hear takes what the other browser said, in the order it said it.
   */
  hear(signal: Signal): void {
    this.#queue(() => this.#take(signal));
  }

  close(): void {
    this.#connection.close();
  }

  #queue(step: () => Promise<void>): void {
    this.#work = this.#work.then(step).catch(() => undefined);
  }

  async #offer(): Promise<void> {
    await this.#connection.setLocalDescription();
    this.#describe();
  }

  async #take({ description, candidate }: Signal): Promise<void> {
    if (description) {
      await this.#connection.setRemoteDescription(description);
      if (description.type === "offer") {
        await this.#connection.setLocalDescription();
        this.#describe();
      }
      for (const early of this.#early.splice(0)) {
        await this.#connection.addIceCandidate(early);
      }
    }
    if (candidate) {
      if (this.#connection.remoteDescription) {
        await this.#connection.addIceCandidate(candidate);
      } else {
        this.#early.push(candidate);
      }
    }
  }

  #describe(): void {
    const local = this.#connection.localDescription;
    if (local) {
      this.#options.send({ description: { type: local.type, sdp: local.sdp } });
    }
  }
}
