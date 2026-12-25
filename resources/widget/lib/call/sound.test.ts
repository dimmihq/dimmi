import { Resampler, rate } from "./capture";
import { Speaker } from "./speaker";

/*
 * tone is a steady sound at a device's rate.
 */
function tone(from: number, seconds: number, hertz: number): Float32Array {
  return Float32Array.from({ length: from * seconds }, (_, i) => Math.sin((2 * Math.PI * hertz * i) / from) * 0.5);
}

describe("the microphone's sound", () => {
  it.each([48_000, 44_100, 24_000])("comes out at the call's rate from a device at %i", (from) => {
    const frames: Int16Array[] = [];
    const resampler = new Resampler(from, (frame) => frames.push(frame));
    const sound = tone(from, 1, 200);
    for (let at = 0; at < sound.length; at += 128) {
      resampler.push(sound.subarray(at, at + 128));
    }

    const samples = frames.flatMap((frame) => [...frame]);
    expect(samples).toHaveLength(rate);
    const turns = samples.filter((sample, i) => i > 0 && sample >= 0 && (samples[i - 1] ?? 0) < 0).length;
    expect(turns).toBeGreaterThanOrEqual(199);
    expect(turns).toBeLessThanOrEqual(200);
    expect(Math.max(...samples)).toBeGreaterThan(16_000);
  });

  it("clips what is too loud rather than wrapping it around", () => {
    const frames: Int16Array[] = [];
    new Resampler(rate, (frame) => frames.push(frame)).push(new Float32Array(960).fill(3));

    expect(frames[0]?.[0]).toBe(32_767);
  });
});

class FakeSource {
  buffer: unknown;
  onended: (() => void) | null = null;
  started = -1;
  stopped = false;
  connect = () => undefined;
  start(at: number) {
    this.started = at;
  }
  stop() {
    this.stopped = true;
  }
}

function speaker() {
  const sources: FakeSource[] = [];
  const heard: Float32Array[] = [];
  const context = {
    currentTime: 1,
    createBuffer: (_: number, length: number, at: number) => ({
      duration: length / at,
      copyToChannel: (samples: Float32Array) => heard.push(samples),
    }),
    createBufferSource: () => {
      const source = new FakeSource();
      sources.push(source);
      return source;
    },
  };

  return { speaker: new Speaker(context as unknown as AudioContext, {} as AudioNode, rate), sources, heard };
}

describe("the agent's voice", () => {
  it("plays pieces back to back", () => {
    const { speaker: out, sources } = speaker();
    out.play(new Int16Array(2400).buffer);
    out.play(new Int16Array(2400).buffer);

    expect(sources[0]?.started).toBeCloseTo(1.08);
    expect(sources[1]?.started).toBeCloseTo(1.18);
    expect(out.busy).toBe(true);
    for (const source of sources) {
      source.onended?.();
    }
    expect(out.busy).toBe(false);
  });

  it("drops what was not heard yet", () => {
    const { speaker: out, sources } = speaker();
    out.play(new Int16Array(2400).buffer);
    out.drop();

    expect(sources[0]?.stopped).toBe(true);
    expect(out.busy).toBe(false);
  });

  it("joins a sample cut in two between pieces", () => {
    const { speaker: out, heard } = speaker();
    const bytes = new Uint8Array(new Int16Array([16_384, -16_384]).buffer);
    out.play(bytes.slice(0, 3).buffer);
    out.play(bytes.slice(3).buffer);

    expect(heard.map((samples) => [...samples])).toEqual([[0.5], [-0.5]]);
  });
});
