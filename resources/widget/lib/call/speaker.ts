/*
 * Plays the agent's voice as it arrives. Each piece is lined up right after
 * the one before, a moment ahead so a slow network does not break words up,
 * and everything not heard yet can be dropped when the visitor talks over it.
 */

/*
 * lead is how far ahead, in seconds, sound starts after a silence.
 */
const lead = 0.08;

export class Speaker {
  readonly #context: AudioContext;
  readonly #out: AudioNode;
  readonly #rate: number;
  readonly #playing = new Set<AudioBufferSourceNode>();
  #next = 0;
  #odd: Uint8Array = new Uint8Array(0);

  constructor(context: AudioContext, out: AudioNode, rate: number) {
    this.#context = context;
    this.#out = out;
    this.#rate = rate;
  }

  /*
   * busy reports whether any sound is still to be heard.
   */
  get busy(): boolean {
    return this.#playing.size > 0;
  }

  /*
   * play lines up one piece of sound, 16-bit samples as they came off the
   * connection.
   */
  play(bytes: ArrayBuffer): void {
    const samples = this.#samples(bytes);
    if (samples.length === 0) {
      return;
    }
    const buffer = this.#context.createBuffer(1, samples.length, this.#rate);
    buffer.copyToChannel(samples, 0);
    const source = this.#context.createBufferSource();
    source.buffer = buffer;
    source.connect(this.#out);
    source.onended = () => this.#playing.delete(source);
    const now = this.#context.currentTime;
    if (this.#next < now) {
      this.#next = now + lead;
    }
    source.start(this.#next);
    this.#next += buffer.duration;
    this.#playing.add(source);
  }

  /*
   * drop silences everything not heard yet.
   */
  drop(): void {
    for (const source of this.#playing) {
      source.onended = null;
      source.stop();
    }
    this.#playing.clear();
    this.#next = 0;
    this.#odd = new Uint8Array(0);
  }

  /*
   * samples reads 16-bit little-endian samples, keeping half a sample back
   * for the next piece when one was cut in two.
   */
  #samples(bytes: ArrayBuffer): Float32Array<ArrayBuffer> {
    const all = new Uint8Array(this.#odd.length + bytes.byteLength);
    all.set(this.#odd);
    all.set(new Uint8Array(bytes), this.#odd.length);
    const count = all.length >> 1;
    this.#odd = all.slice(count * 2);
    const view = new DataView(all.buffer);
    const samples = new Float32Array(count);
    for (let i = 0; i < count; i++) {
      samples[i] = view.getInt16(i * 2, true) / 32_768;
    }

    return samples;
  }
}
