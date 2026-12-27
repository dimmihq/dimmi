/*
 * The person's voice as the server wants it: 16-bit samples, 24,000 a
 * second, in one channel. The server writes the call down from it.
 */
export const rate = 24_000;

/*
 * Format is how the phone delivers its microphone's sound.
 */
export interface Format {
  rate: number;
  channels: number;
}

const deviceRates = [16_000, 24_000, 32_000, 44_100, 48_000];

/*
 * formatOf works out the format from how many samples arrived in how much
 * time, since the phone doesn't say. More than one channel can carry at
 * the highest rate means two.
 */
export function formatOf(samples: number, milliseconds: number): Format {
  const perSecond = (samples * 1000) / milliseconds;
  const channels = perSecond > 60_000 ? 2 : 1;
  const wanted = perSecond / channels;
  const nearest = deviceRates.reduce((best, next) => (Math.abs(next - wanted) < Math.abs(best - wanted) ? next : best));

  return { rate: nearest, channels };
}

/*
 * samplesIn reads 16-bit samples from bytes, which may start anywhere in
 * their buffer.
 */
export function samplesIn(bytes: Uint8Array): Int16Array {
  return new Int16Array(bytes.slice(0, bytes.length - (bytes.length % 2)).buffer);
}

/*
 * Resampler averages the phone's samples down to the call's rate. It
 * remembers where it was between pieces, so none of them clicks.
 */
export class Resampler {
  readonly #step: number;
  readonly #channels: number;
  #sum = 0;
  #weight = 0;

  constructor(from: Format) {
    this.#step = from.rate / rate;
    this.#channels = from.channels;
  }

  push(samples: Int16Array): Int16Array {
    const out: number[] = [];
    for (let at = 0; at < samples.length; at += this.#channels) {
      const sample = samples[at] ?? 0;
      let left = 1;
      while (this.#weight + left >= this.#step) {
        const part = this.#step - this.#weight;
        out.push(Math.round((this.#sum + sample * part) / this.#step));
        left -= part;
        this.#sum = 0;
        this.#weight = 0;
      }
      this.#sum += sample * left;
      this.#weight += left;
    }

    return Int16Array.from(out);
  }
}

/*
 * frameBytes is the largest piece sent at once: a tenth of a second.
 */
const frameBytes = (rate / 10) * 2;

export function framesOf(samples: Int16Array): ArrayBuffer[] {
  const bytes = samples.slice().buffer as ArrayBuffer;
  const frames: ArrayBuffer[] = [];
  for (let at = 0; at < bytes.byteLength; at += frameBytes) {
    frames.push(bytes.slice(at, at + frameBytes));
  }

  return frames;
}
