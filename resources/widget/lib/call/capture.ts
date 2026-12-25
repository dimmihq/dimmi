/*
 * Turns the microphone into the sound a call sends: 16-bit samples, 24,000
 * a second, whatever rate the visitor's device records at. It runs on the
 * browser's sound thread, so a busy page never makes the caller stutter.
 *
 * The file is loaded twice under one address: by the call, which reads the
 * address from here, and by the sound thread, which registers the processor.
 * That keeps it working on pages whose security policy refuses scripts made
 * on the fly. It must import nothing for the same reason.
 */

/*
 * rate is how many samples a second a call carries, both ways.
 */
export const rate = 24_000;

/*
 * address is where the sound thread loads this same file from.
 */
export const address = import.meta.url;

/*
 * processor is the name the sound thread knows the capture by.
 */
export const processor = "dimmi-capture";

/*
 * frameSize is how many samples travel together: 40 ms of sound.
 */
const frameSize = 960;

/*
 * Resampler averages the device's samples down to the call's rate, and
 * hands on a frame each time one is full.
 */
export class Resampler {
  readonly #step: number;
  #frame = new Int16Array(frameSize);
  #filled = 0;
  #sum = 0;
  #weight = 0;

  constructor(
    from: number,
    private readonly frame: (samples: Int16Array) => void,
  ) {
    this.#step = from / rate;
  }

  push(samples: Float32Array): void {
    for (const sample of samples) {
      let left = 1;
      while (this.#weight + left >= this.#step) {
        const part = this.#step - this.#weight;
        this.#write((this.#sum + sample * part) / this.#step);
        left -= part;
        this.#sum = 0;
        this.#weight = 0;
      }
      this.#sum += sample * left;
      this.#weight += left;
    }
  }

  #write(sample: number): void {
    this.#frame[this.#filled++] = Math.round(Math.max(-1, Math.min(1, sample)) * 32_767);
    if (this.#filled === frameSize) {
      this.frame(this.#frame);
      this.#frame = new Int16Array(frameSize);
      this.#filled = 0;
    }
  }
}

/*
 * SoundThread is what the browser offers only on its sound thread.
 */
interface SoundThread {
  sampleRate: number;
  AudioWorkletProcessor: new () => { port: MessagePort };
  registerProcessor(name: string, processor: unknown): void;
}

const thread = globalThis as unknown as Partial<SoundThread>;

if (thread.registerProcessor && thread.AudioWorkletProcessor) {
  const from = thread.sampleRate ?? rate;
  thread.registerProcessor(
    processor,
    class extends thread.AudioWorkletProcessor {
      readonly #resampler = new Resampler(from, (samples) => this.port.postMessage(samples.buffer, [samples.buffer]));

      process([input]: Float32Array[][]): boolean {
        if (input?.[0]) {
          this.#resampler.push(input[0]);
        }
        return true;
      }
    },
  );
}
