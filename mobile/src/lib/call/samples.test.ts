import { describe, expect, it } from "vitest";

import { formatOf, framesOf, Resampler, rate, samplesIn } from "./samples";

/* tone is a steady sound, 16 bits a sample. */
function tone(from: number, seconds: number, channels = 1): Int16Array {
  return Int16Array.from(
    { length: from * seconds * channels },
    (_, i) => Math.sin((2 * Math.PI * 200 * Math.floor(i / channels)) / from) * 16_000,
  );
}

describe("formatOf", () => {
  it.each([
    [47_100, { rate: 48_000, channels: 1 }],
    [94_500, { rate: 48_000, channels: 2 }],
    [16_300, { rate: 16_000, channels: 1 }],
    [44_000, { rate: 44_100, channels: 1 }],
  ])("reads %i samples in a second", (samples, format) => {
    expect(formatOf(samples, 1000)).toEqual(format);
  });
});

describe("Resampler", () => {
  it.each([
    [48_000, 1],
    [48_000, 2],
    [44_100, 1],
    [16_000, 1],
  ])("brings %i samples a second in %i channels to the call's rate", (from, channels) => {
    const resampler = new Resampler({ rate: from, channels });
    const sound = tone(from, 1, channels);
    const out: number[] = [];
    for (let at = 0; at < sound.length; at += 960) {
      out.push(...resampler.push(sound.subarray(at, at + 960)));
    }
    const turns = out.filter((sample, i) => i > 0 && sample >= 0 && (out[i - 1] ?? 0) < 0).length;

    expect(Math.abs(out.length - rate)).toBeLessThanOrEqual(1);
    expect(Math.abs(turns - 200)).toBeLessThanOrEqual(1);
  });
});

it("reads samples that start in the middle of a buffer and cuts them into frames", () => {
  const bytes = new Uint8Array([9, 1, 0, 2, 0, 7]).subarray(1);

  expect([...samplesIn(bytes)]).toEqual([1, 2]);
  expect(framesOf(new Int16Array(3000)).map((frame) => frame.byteLength)).toEqual([4800, 1200]);
});
